package dashboard

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, controller *Controller) {
	dash := api.Group("/financeiro/dashboard")
	{
		// Painel completo (resumo, projetos, fluxo, vencimentos, movimentações)
		dash.GET("", controller.BuscarDashboard)

		// Só os números principais
		dash.GET("/resumo", controller.BuscarResumo)

		// Parcelas atrasadas e próximas
		dash.GET("/vencimentos", controller.ListarVencimentos)
	}
}
