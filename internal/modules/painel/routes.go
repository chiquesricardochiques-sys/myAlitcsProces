package painel

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, h *Controller) {
	api.GET("/painel", h.painel)
}
