package projetos

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, controller *Controller) {
	financeiro := api.Group("/financeiro")
	{
		// Resumo financeiro global ou por projeto
		financeiro.GET("/resumo", controller.BuscarResumo)

		// Contas
		financeiro.POST("/contas", controller.CriarConta)
		financeiro.GET("/contas", controller.ListarContas)
		financeiro.GET("/contas/:conta_id", controller.BuscarConta)
		financeiro.DELETE("/contas/:conta_id", controller.ExcluirConta)

		// Parcelas
		financeiro.POST(
			"/contas/:conta_id/parcelas",
			controller.CriarParcela,
		)

		financeiro.GET(
			"/contas/:conta_id/parcelas",
			controller.ListarParcelas,
		)

		// Pagamentos
		financeiro.POST(
			"/parcelas/:parcela_id/pagamentos",
			controller.RegistrarPagamento,
		)

		financeiro.GET(
			"/parcelas/:parcela_id/pagamentos",
			controller.ListarPagamentos,
		)

		// Extrato de entradas e saídas
		financeiro.GET(
			"/movimentacoes",
			controller.ListarMovimentacoes,
		)

		// Resumo financeiro de um processo
		financeiro.GET(
			"/projetos/processos/:processo_id",
			controller.BuscarResumoProcesso,
		)

		financeiro.GET("/projetos/tarefas/:tarefa_id", controller.BuscarResumoFinanceiroTarefa)
	}
}