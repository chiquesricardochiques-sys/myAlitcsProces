package dashboard

import (
	"context"
	"database/sql"
	"math"
	"time"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// Parcelas com o total já pago de cada uma.
const parcelasComPago = `
	FROM financeiro_parcelas p
	INNER JOIN financeiro_contas c
		ON c.id = p.conta_id
	LEFT JOIN (
		SELECT parcela_id, SUM(valor_pago) AS total
		FROM financeiro_pagamentos
		GROUP BY parcela_id
	) pg ON pg.parcela_id = p.id
`

func dataCurta(valor string) string {
	if len(valor) > 10 {
		return valor[:10]
	}
	return valor
}

// =====================================================
// PROJETO
// =====================================================

func (r *Repository) ProjetoExiste(
	ctx context.Context,
	id uint64,
) (bool, error) {
	var existe bool

	err := r.DB.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM projetos WHERE id = ?)
	`, id).Scan(&existe)

	return existe, err
}

// =====================================================
// RESUMO
// =====================================================

func (r *Repository) BuscarResumo(
	ctx context.Context,
	projetoID uint64,
) (*Resumo, error) {
	resumo := &Resumo{}

	// 1) Valores das contas (exceto canceladas)
	err := r.DB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN tipo = 'receber' THEN valor_total END), 0),
			COALESCE(SUM(CASE WHEN tipo = 'pagar'   THEN valor_total END), 0),
			COUNT(*),
			COUNT(CASE WHEN status IN ('aberta', 'parcial') THEN 1 END)
		FROM financeiro_contas
		WHERE status <> 'cancelada'
		  AND (? = 0 OR projeto_id = ?)
	`, projetoID, projetoID).Scan(
		&resumo.TotalReceber,
		&resumo.TotalPagar,
		&resumo.ContasTotal,
		&resumo.ContasAbertas,
	)
	if err != nil {
		return nil, err
	}

	// 2) Pagamentos efetivados
	err = r.DB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN c.tipo = 'receber' THEN pg.valor_pago END), 0),
			COALESCE(SUM(CASE WHEN c.tipo = 'pagar'   THEN pg.valor_pago END), 0)
		FROM financeiro_pagamentos pg
		INNER JOIN financeiro_parcelas p
			ON p.id = pg.parcela_id
		INNER JOIN financeiro_contas c
			ON c.id = p.conta_id
		WHERE c.status <> 'cancelada'
		  AND (? = 0 OR c.projeto_id = ?)
	`, projetoID, projetoID).Scan(
		&resumo.TotalRecebido,
		&resumo.TotalPago,
	)
	if err != nil {
		return nil, err
	}

	// 3) Movimentações (dinheiro que realmente entrou e saiu)
	err = r.DB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN tipo = 'entrada' THEN valor END), 0),
			COALESCE(SUM(CASE WHEN tipo = 'saida'   THEN valor END), 0)
		FROM financeiro_movimentacoes
		WHERE (? = 0 OR projeto_id = ?)
	`, projetoID, projetoID).Scan(
		&resumo.TotalEntradas,
		&resumo.TotalSaidas,
	)
	if err != nil {
		return nil, err
	}

	// 4) Vencidas e a vencer em 7 dias, por tipo
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			t.tipo,
			COALESCE(SUM(CASE WHEN t.venc < CURDATE() THEN t.pendente END), 0),
			COUNT(CASE WHEN t.venc < CURDATE() THEN 1 END),
			COALESCE(SUM(CASE
				WHEN t.venc >= CURDATE()
				 AND t.venc <= DATE_ADD(CURDATE(), INTERVAL 7 DAY)
				THEN t.pendente END), 0)
		FROM (
			SELECT
				c.tipo AS tipo,
				p.data_vencimento AS venc,
				p.valor - COALESCE(pg.total, 0) AS pendente
			`+parcelasComPago+`
			WHERE c.status <> 'cancelada'
			  AND p.status <> 'cancelada'
			  AND (? = 0 OR c.projeto_id = ?)
		) t
		WHERE t.pendente > 0.001
		GROUP BY t.tipo
	`, projetoID, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			tipo    string
			vencido float64
			qtd     int
			vence7d float64
		)

		if err := rows.Scan(&tipo, &vencido, &qtd, &vence7d); err != nil {
			return nil, err
		}

		switch tipo {
		case "receber":
			resumo.VencidoReceber = vencido
			resumo.QtdVencidasReceber = qtd
			resumo.Vence7dReceber = vence7d
		case "pagar":
			resumo.VencidoPagar = vencido
			resumo.QtdVencidasPagar = qtd
			resumo.Vence7dPagar = vence7d
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return resumo, nil
}

// =====================================================
// POR PROJETO
// =====================================================

func (r *Repository) ListarProjetos(
	ctx context.Context,
	projetoID uint64,
) ([]ProjetoResumo, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			pr.id,
			pr.nome,
			COALESCE(SUM(CASE WHEN c.tipo = 'receber' THEN c.valor_total END), 0),
			COALESCE(SUM(CASE WHEN c.tipo = 'pagar'   THEN c.valor_total END), 0),
			COALESCE(SUM(CASE WHEN c.tipo = 'receber' THEN cp.pago END), 0),
			COALESCE(SUM(CASE WHEN c.tipo = 'pagar'   THEN cp.pago END), 0)
		FROM projetos pr
		LEFT JOIN financeiro_contas c
			ON c.projeto_id = pr.id
		   AND c.status <> 'cancelada'
		LEFT JOIN (
			SELECT p.conta_id, SUM(pg.valor_pago) AS pago
			FROM financeiro_parcelas p
			INNER JOIN financeiro_pagamentos pg
				ON pg.parcela_id = p.id
			GROUP BY p.conta_id
		) cp ON cp.conta_id = c.id
		WHERE (? = 0 OR pr.id = ?)
		GROUP BY pr.id, pr.nome
		ORDER BY pr.nome
	`, projetoID, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]ProjetoResumo, 0)

	for rows.Next() {
		var p ProjetoResumo

		if err := rows.Scan(
			&p.ProjetoID,
			&p.ProjetoNome,
			&p.TotalReceber,
			&p.TotalPagar,
			&p.TotalRecebido,
			&p.TotalPago,
		); err != nil {
			return nil, err
		}

		lista = append(lista, p)
	}

	return lista, rows.Err()
}

// =====================================================
// FLUXO MENSAL (preenche meses sem movimento com zero)
// =====================================================

func (r *Repository) FluxoMensal(
	ctx context.Context,
	projetoID uint64,
	meses int,
) ([]FluxoMes, error) {
	agora := time.Now()

	primeiro := time.Date(
		agora.Year(), agora.Month(), 1, 0, 0, 0, 0, agora.Location(),
	).AddDate(0, -(meses - 1), 0)

	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			DATE_FORMAT(data_movimentacao, '%Y-%m'),
			COALESCE(SUM(CASE WHEN tipo = 'entrada' THEN valor END), 0),
			COALESCE(SUM(CASE WHEN tipo = 'saida'   THEN valor END), 0)
		FROM financeiro_movimentacoes
		WHERE data_movimentacao >= ?
		  AND (? = 0 OR projeto_id = ?)
		GROUP BY DATE_FORMAT(data_movimentacao, '%Y-%m')
	`, primeiro.Format("2006-01-02"), projetoID, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	porMes := make(map[string]FluxoMes)

	for rows.Next() {
		var f FluxoMes

		if err := rows.Scan(&f.Mes, &f.Entradas, &f.Saidas); err != nil {
			return nil, err
		}

		porMes[f.Mes] = f
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	fluxo := make([]FluxoMes, 0, meses)

	for i := 0; i < meses; i++ {
		chave := primeiro.AddDate(0, i, 0).Format("2006-01")

		f, ok := porMes[chave]
		if !ok {
			f = FluxoMes{Mes: chave}
		}

		f.Saldo = f.Entradas - f.Saidas
		fluxo = append(fluxo, f)
	}

	return fluxo, nil
}

// =====================================================
// VENCIMENTOS (atrasadas + próximas)
// =====================================================

func (r *Repository) ListarVencimentos(
	ctx context.Context,
	projetoID uint64,
	dias int,
	limite int,
) ([]Vencimento, error) {
	agora := time.Now()

	hoje := time.Date(
		agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC,
	)

	ate := hoje.AddDate(0, 0, dias).Format("2006-01-02")

	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			p.id,
			p.conta_id,
			p.numero_parcela,
			c.descricao,
			COALESCE(c.pessoa_nome, ''),
			c.tipo,
			c.projeto_id,
			pr.nome,
			p.data_vencimento,
			p.valor - COALESCE(pg.total, 0)
		`+parcelasComPago+`
		INNER JOIN projetos pr
			ON pr.id = c.projeto_id
		WHERE c.status <> 'cancelada'
		  AND p.status <> 'cancelada'
		  AND p.valor - COALESCE(pg.total, 0) > 0.001
		  AND p.data_vencimento <= ?
		  AND (? = 0 OR c.projeto_id = ?)
		ORDER BY p.data_vencimento ASC, p.id ASC
		LIMIT ?
	`, ate, projetoID, projetoID, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Vencimento, 0)

	for rows.Next() {
		var v Vencimento

		if err := rows.Scan(
			&v.ParcelaID,
			&v.ContaID,
			&v.NumeroParcela,
			&v.Descricao,
			&v.PessoaNome,
			&v.Tipo,
			&v.ProjetoID,
			&v.ProjetoNome,
			&v.DataVencimento,
			&v.ValorPendente,
		); err != nil {
			return nil, err
		}

		v.DataVencimento = dataCurta(v.DataVencimento)

		if venc, err := time.Parse("2006-01-02", v.DataVencimento); err == nil {
			v.DiasParaVencer = int(math.Round(venc.Sub(hoje).Hours() / 24))
			v.Atrasada = v.DiasParaVencer < 0
		}

		lista = append(lista, v)
	}

	return lista, rows.Err()
}

// =====================================================
// ÚLTIMAS MOVIMENTAÇÕES
// =====================================================

func (r *Repository) UltimasMovimentacoes(
	ctx context.Context,
	projetoID uint64,
	limite int,
) ([]Movimentacao, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			m.id,
			m.projeto_id,
			COALESCE(pr.nome, ''),
			m.tipo,
			COALESCE(m.origem, ''),
			COALESCE(m.destino, ''),
			m.descricao,
			m.valor,
			COALESCE(m.forma_pagamento, 'outro'),
			m.data_movimentacao
		FROM financeiro_movimentacoes m
		LEFT JOIN projetos pr
			ON pr.id = m.projeto_id
		WHERE (? = 0 OR m.projeto_id = ?)
		ORDER BY m.data_movimentacao DESC, m.id DESC
		LIMIT ?
	`, projetoID, projetoID, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Movimentacao, 0)

	for rows.Next() {
		var (
			m         Movimentacao
			projetoPK sql.NullInt64
		)

		if err := rows.Scan(
			&m.ID,
			&projetoPK,
			&m.ProjetoNome,
			&m.Tipo,
			&m.Origem,
			&m.Destino,
			&m.Descricao,
			&m.Valor,
			&m.FormaPagamento,
			&m.DataMovimentacao,
		); err != nil {
			return nil, err
		}

		if projetoPK.Valid {
			v := uint64(projetoPK.Int64)
			m.ProjetoID = &v
		}

		m.DataMovimentacao = dataCurta(m.DataMovimentacao)

		lista = append(lista, m)
	}

	return lista, rows.Err()
}
