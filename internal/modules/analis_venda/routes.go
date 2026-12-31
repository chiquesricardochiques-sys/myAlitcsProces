// Package analisevenda reúne todo o módulo de análise de vendas:
// projetos, análises, as 6 etapas, o fechamento e o resumo.
package analisevenda

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

type modulo struct {
	db *sql.DB

	prospeccao   *recurso[Prospeccao, ProspeccaoInput]
	qualificacao *recurso[Qualificacao, QualificacaoInput]
	propostas    *recurso[Proposta, PropostaInput]
	negociacoes  *recurso[Negociacao, NegociacaoInput]
	pedidos      *recurso[Pedido, PedidoInput]
	posVenda     *recurso[PosVenda, PosVendaInput]
	fechamentos  *recurso[Fechamento, FechamentoInput]
}

func RegisterRoutes(api *gin.RouterGroup, db *sql.DB) {
	m := &modulo{
		db:           db,
		prospeccao:   novaProspeccao(db),
		qualificacao: novaQualificacao(db),
		propostas:    novaProposta(db),
		negociacoes:  novaNegociacao(db),
		pedidos:      novoPedido(db),
		posVenda:     novoPosVenda(db),
		fechamentos:  novoFechamento(db),
	}

	base := api.Group("/analis-venda")

	// Projetos e análises
	projetos := base.Group("/projetos")
	projetos.GET("", m.httpListarProjetos)
	projetos.GET("/:id", m.httpBuscarProjeto)
	projetos.GET("/:id/analises", m.httpListarAnalises)
	projetos.POST("/:id/analises", m.httpCriarAnalise)

	// Visão completa de uma análise e resumo do fechamento
	base.GET("/analises/:id", m.httpAnaliseCompleta)
	base.GET("/resumo-fechamento", m.httpResumo)

	// Etapas (mesmas rotas de antes) + fechamentos
	m.prospeccao.rotas(base, "/prospeccao")
	m.qualificacao.rotas(base, "/qualificacao")
	m.propostas.rotas(base, "/propostas")
	m.negociacoes.rotas(base, "/negociacoes")
	m.pedidos.rotas(base, "/pedidos")
	m.posVenda.rotas(base, "/pos-venda")
	m.fechamentos.rotas(base, "/fechamentos")
}