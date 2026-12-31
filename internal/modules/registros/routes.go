package registros

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, c *Controller) {
	api.GET("/projetos/:id/plugins/:slug", c.Tela)
	api.GET("/projetos/:id/pendentes", c.Pendentes)
	api.POST("/projetos/:id/plugins/:slug/registros", c.Criar)

	api.PUT("/registros/:registro_id", c.Atualizar)
	api.POST("/registros/:registro_id/aceitar", c.Aceitar)
	api.DELETE("/registros/:registro_id", c.Excluir)
}
