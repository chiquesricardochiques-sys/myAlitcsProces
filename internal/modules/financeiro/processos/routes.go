package processos

import "github.com/gin-gonic/gin"

func RegistrarProcessosFinanceiro(
	router *gin.RouterGroup,
	ctrl *ProcessosFinanceiroController,
) {
	financeiro := router.Group("/financeiro/processos")

	// Financeiro do processo
	financeiro.GET("/:processo_id", ctrl.BuscarFinanceiro)
	financeiro.PUT("/:processo_id", ctrl.AtualizarFinanceiro)

	// Contas do processo
	financeiro.GET("/:processo_id/contas", ctrl.ListarContas)
	financeiro.POST("/:processo_id/contas", ctrl.CriarConta)

	// Contas
	financeiro.GET("/contas/:conta_id", ctrl.BuscarConta)
	financeiro.DELETE("/contas/:conta_id", ctrl.ExcluirConta)

	// Parcelas
	financeiro.GET("/contas/:conta_id/parcelas", ctrl.ListarParcelas)
	financeiro.POST("/contas/:conta_id/parcelas", ctrl.CriarParcela)

	// Pagamentos
	financeiro.POST("/parcelas/:parcela_id/pagamentos", ctrl.CriarPagamento)
}