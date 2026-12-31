package analisevenda

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AnaliseCompleta junta a análise com todas as etapas e o fechamento.
type AnaliseCompleta struct {
	Analise      AnaliseVenda  `json:"analise"`
	EtapaAtual   string        `json:"etapa_atual"`
	Prospeccao   *Prospeccao   `json:"prospeccao"`
	Qualificacao *Qualificacao `json:"qualificacao"`
	Proposta     *Proposta     `json:"proposta"`
	Negociacao   *Negociacao   `json:"negociacao"`
	Pedido       *Pedido       `json:"pedido"`
	PosVenda     *PosVenda     `json:"pos_venda"`
	Fechamento   *Fechamento   `json:"fechamento"`
}

func (a *AnaliseCompleta) calcularEtapa() {
	switch {
	case a.PosVenda != nil:
		a.EtapaAtual = "pos_venda"
	case a.Pedido != nil:
		a.EtapaAtual = "pedido"
	case a.Negociacao != nil:
		a.EtapaAtual = "negociacao"
	case a.Proposta != nil:
		a.EtapaAtual = "proposta"
	case a.Qualificacao != nil:
		a.EtapaAtual = "qualificacao"
	case a.Prospeccao != nil:
		a.EtapaAtual = "prospeccao"
	default:
		a.EtapaAtual = "sem_etapa"
	}
}

// GET /analis-venda/analises/:id
func (m *modulo) httpAnaliseCompleta(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	analise, err := m.buscarAnalise(int64(id))
	if err != nil {
		responderErro(c, err)
		return
	}

	out := AnaliseCompleta{Analise: *analise}

	if out.Prospeccao, err = m.prospeccao.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}
	if out.Qualificacao, err = m.qualificacao.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}
	if out.Proposta, err = m.propostas.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}
	if out.Negociacao, err = m.negociacoes.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}
	if out.Pedido, err = m.pedidos.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}
	if out.PosVenda, err = m.posVenda.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}
	if out.Fechamento, err = m.fechamentos.porAnalise(id); err != nil {
		responderErro(c, err)
		return
	}

	out.calcularEtapa()

	c.JSON(http.StatusOK, gin.H{"dados": out})
}