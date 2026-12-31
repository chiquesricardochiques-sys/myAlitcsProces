package competencias

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, h *Controller) {
	g := api.Group("/competencias")

	g.GET("", h.visao)
	g.GET("/plugins", h.plugins)
	g.POST("", h.criar)
	g.PUT("/:id", h.atualizar)
	g.DELETE("/:id", h.excluir)
	g.POST("/:id/avaliar", h.avaliar)
	g.POST("/:id/desenvolver", h.desenvolver)
}
