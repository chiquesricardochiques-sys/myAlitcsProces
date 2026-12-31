package itens

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, c *Controller) {
	api.GET("/projetos/:id/plugins/:slug/itens", c.Listar)
	api.POST("/projetos/:id/plugins/:slug/itens", c.Criar)

	api.PUT("/itens/:item_id", c.Atualizar)
	api.DELETE("/itens/:item_id", c.Excluir)
}
