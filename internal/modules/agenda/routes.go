package agenda

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, h *Controller) {
	g := api.Group("/agenda")

	g.GET("/semana", h.semana)
	g.GET("/conflitos", h.conflitos)
	g.POST("/compromissos", h.criar)
	g.GET("/compromissos/:id", h.obter)
	g.PUT("/compromissos/:id", h.atualizar)
	g.DELETE("/compromissos/:id", h.excluir)
	g.POST("/compromissos/:id/marcar", h.marcar)
}
