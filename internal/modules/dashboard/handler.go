package dashboard

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetDashboard(c *gin.Context) {
	resultado, err := h.service.GetDashboard(c.Request.Context())

	if err != nil {
		log.Printf("dashboard: %v", err)

		c.JSON(http.StatusInternalServerError, gin.H{
			"erro": "erro ao carregar dashboard",
		})
		return
	}

	c.JSON(http.StatusOK, resultado)
}