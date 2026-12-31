package analisevenda

import (
	"database/sql"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
)

type EtapaFunil struct {
	Etapa        string  `json:"etapa"`
	Chegaram     int     `json:"chegaram"`
	ConversaoPct float64 `json:"conversao_pct"` // sobre a etapa anterior
}

type ItemContagem struct {
	Nome  string `json:"nome"`
	Total int    `json:"total"`
}

type Gargalo struct {
	De       string `json:"de"`
	Para     string `json:"para"`
	Perderam int    `json:"perderam"`
}

type ResumoFechamento struct {
	ProjetoID       *uint64        `json:"projeto_id"`
	TotalAnalises   int            `json:"total_analises"`
	Ganhos          int            `json:"ganhos"`
	Perdidos        int            `json:"perdidos"`
	Cancelados      int            `json:"cancelados"`
	EmAndamento     int            `json:"em_andamento"`
	TaxaGanhoPct    float64        `json:"taxa_ganho_pct"` // ganhos / (ganhos + perdidos)
	ValorGanho      float64        `json:"valor_ganho"`
	TicketMedio     float64        `json:"ticket_medio"`
	CicloMedioDias  float64        `json:"ciclo_medio_dias"` // só vendas ganhas
	Funil           []EtapaFunil   `json:"funil"`
	Gargalo         *Gargalo       `json:"gargalo"`
	PerdasPorMotivo []ItemContagem `json:"perdas_por_motivo"`
	PerdasPorEtapa  []ItemContagem `json:"perdas_por_etapa"`
	AbertasPorEtapa []ItemContagem `json:"abertas_por_etapa"`
}

const fromAnalises = `
	FROM analises_vendas a
	LEFT JOIN vendas_prospeccao  pr ON pr.analise_venda_id = a.id
	LEFT JOIN vendas_qualificacao q ON q.analise_venda_id  = a.id
	LEFT JOIN vendas_propostas   p  ON p.analise_venda_id  = a.id
	LEFT JOIN vendas_negociacoes n  ON n.analise_venda_id  = a.id
	LEFT JOIN vendas_pedidos     pd ON pd.analise_venda_id = a.id
	LEFT JOIN vendas_pos_venda   pv ON pv.analise_venda_id = a.id
	LEFT JOIN vendas_fechamentos f  ON f.analise_venda_id  = a.id
	WHERE (? = 0 OR a.projeto_id = ?)`

// etapa mais avançada que a análise já tem registrada.
const etapaDerivada = `CASE
		WHEN pv.id IS NOT NULL THEN 'pos_venda'
		WHEN pd.id IS NOT NULL THEN 'pedido'
		WHEN n.id  IS NOT NULL THEN 'negociacao'
		WHEN p.id  IS NOT NULL THEN 'proposta'
		WHEN q.id  IS NOT NULL THEN 'qualificacao'
		WHEN pr.id IS NOT NULL THEN 'prospeccao'
		ELSE 'sem_etapa'
	END`

func arredondar(v float64) float64 {
	return math.Round(v*10) / 10
}

func (m *modulo) resumo(projetoID uint64) (*ResumoFechamento, error) {
	var (
		total                        int
		etapas                       [6]int
		ganhos, perdidos, cancelados int
		valorGanho                   float64
		ticket, ciclo                sql.NullFloat64
	)

	err := m.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(pr.id IS NOT NULL), 0),
			COALESCE(SUM(q.id  IS NOT NULL), 0),
			COALESCE(SUM(p.id  IS NOT NULL), 0),
			COALESCE(SUM(n.id  IS NOT NULL), 0),
			COALESCE(SUM(pd.id IS NOT NULL), 0),
			COALESCE(SUM(pv.id IS NOT NULL), 0),
			COALESCE(SUM(f.resultado = 'ganho'), 0),
			COALESCE(SUM(f.resultado = 'perdido'), 0),
			COALESCE(SUM(f.resultado = 'cancelado'), 0),
			COALESCE(SUM(CASE WHEN f.resultado = 'ganho' THEN f.valor_fechado END), 0),
			AVG(CASE WHEN f.resultado = 'ganho' THEN f.valor_fechado END),
			AVG(CASE WHEN f.resultado = 'ganho'
				THEN DATEDIFF(COALESCE(f.data_fechamento, DATE(f.atualizado_em)), DATE(a.criado_em))
			END)`+fromAnalises, projetoID, projetoID,
	).Scan(
		&total,
		&etapas[0], &etapas[1], &etapas[2], &etapas[3], &etapas[4], &etapas[5],
		&ganhos, &perdidos, &cancelados,
		&valorGanho, &ticket, &ciclo,
	)
	if err != nil {
		return nil, err
	}

	r := &ResumoFechamento{
		TotalAnalises:   total,
		Ganhos:          ganhos,
		Perdidos:        perdidos,
		Cancelados:      cancelados,
		EmAndamento:     total - ganhos - perdidos - cancelados,
		ValorGanho:      valorGanho,
		TicketMedio:     arredondar(ticket.Float64),
		CicloMedioDias:  arredondar(ciclo.Float64),
		Funil:           make([]EtapaFunil, 0, len(etapas)),
		PerdasPorMotivo: []ItemContagem{},
		PerdasPorEtapa:  []ItemContagem{},
		AbertasPorEtapa: []ItemContagem{},
	}

	if projetoID != 0 {
		r.ProjetoID = &projetoID
	}

	if ganhos+perdidos > 0 {
		r.TaxaGanhoPct = arredondar(float64(ganhos) / float64(ganhos+perdidos) * 100)
	}

	// Funil: quantas análises chegaram em cada etapa.
	nomes := []string{"prospeccao", "qualificacao", "proposta", "negociacao", "pedido", "pos_venda"}
	maiorQueda := 0

	for i, nome := range nomes {
		pct := 0.0

		if i == 0 {
			if etapas[0] > 0 {
				pct = 100
			}
		} else {
			if etapas[i-1] > 0 {
				pct = arredondar(float64(etapas[i]) / float64(etapas[i-1]) * 100)
			}

			if queda := etapas[i-1] - etapas[i]; queda > maiorQueda {
				maiorQueda = queda
				r.Gargalo = &Gargalo{De: nomes[i-1], Para: nome, Perderam: queda}
			}
		}

		r.Funil = append(r.Funil, EtapaFunil{Etapa: nome, Chegaram: etapas[i], ConversaoPct: pct})
	}

	// Perdas por motivo.
	rows, err := m.db.Query(`
		SELECT
			COALESCE(
				NULLIF(TRIM(f.motivo), ''),
				NULLIF(TRIM(LEFT(n.motivo_perda, 255)), ''),
				'não informado'
			) AS rotulo,
			COUNT(*)`+fromAnalises+`
			AND f.resultado = 'perdido'
		GROUP BY rotulo
		ORDER BY COUNT(*) DESC`, projetoID, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item ItemContagem

		if err := rows.Scan(&item.Nome, &item.Total); err != nil {
			return nil, err
		}

		r.PerdasPorMotivo = append(r.PerdasPorMotivo, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Onde as análises perdidas e as ainda abertas estão paradas.
	rows2, err := m.db.Query(`
		SELECT
			CASE WHEN f.resultado = 'perdido'
				THEN COALESCE(NULLIF(f.etapa_final, ''), `+etapaDerivada+`)
				ELSE `+etapaDerivada+`
			END AS etapa_parada,
			CASE WHEN f.resultado = 'perdido' THEN 'perdido' ELSE 'aberta' END AS situacao,
			COUNT(*)`+fromAnalises+`
			AND COALESCE(f.resultado, 'em_andamento') IN ('em_andamento', 'perdido')
		GROUP BY etapa_parada, situacao
		ORDER BY COUNT(*) DESC`, projetoID, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()

	for rows2.Next() {
		var etapa, situacao string
		var qtd int

		if err := rows2.Scan(&etapa, &situacao, &qtd); err != nil {
			return nil, err
		}

		if situacao == "perdido" {
			r.PerdasPorEtapa = append(r.PerdasPorEtapa, ItemContagem{Nome: etapa, Total: qtd})
		} else {
			r.AbertasPorEtapa = append(r.AbertasPorEtapa, ItemContagem{Nome: etapa, Total: qtd})
		}
	}

	return r, rows2.Err()
}

// GET /analis-venda/resumo-fechamento?projeto_id=ID  (projeto_id é opcional)
func (m *modulo) httpResumo(c *gin.Context) {
	var projetoID uint64

	if valor := c.Query("projeto_id"); valor != "" {
		id, err := lerID(valor)
		if err != nil {
			responderErro(c, err)
			return
		}

		if _, err := m.buscarProjeto(int64(id)); err != nil {
			responderErro(c, err)
			return
		}

		projetoID = id
	}

	r, err := m.resumo(projetoID)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": r})
}