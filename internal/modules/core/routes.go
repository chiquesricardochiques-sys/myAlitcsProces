package core

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, c *Controller) {
	// Capa do app: etapas + plugins + projetos numa chamada só
	api.GET("/inicio", c.Inicio)

	// Jornada
	api.GET("/jornada/etapas", c.Etapas)

	// Catálogo de plugins
	api.GET("/plugins", c.Plugins)
	api.GET("/plugins/:slug", c.Plugin)

	// Projetos
	projetos := api.Group("/projetos")
	{
		projetos.GET("", c.ListarProjetos)
		projetos.POST("", c.CriarProjeto)
		projetos.GET("/:id", c.BuscarProjeto)
		projetos.PUT("/:id", c.AtualizarProjeto)
		projetos.DELETE("/:id", c.ExcluirProjeto)

		projetos.PUT("/:id/etapa", c.MudarEtapa)
		projetos.GET("/:id/eventos", c.Eventos)

		projetos.POST("/:id/plugins/:slug", c.LigarPlugin)
		projetos.DELETE("/:id/plugins/:slug", c.DesligarPlugin)
	}
}
