package painel

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

type Controller struct{ svc *Service }

func NewController(svc *Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) painel(c *gin.Context) {
	r, err := h.svc.Painel(c.Request.Context())
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}
