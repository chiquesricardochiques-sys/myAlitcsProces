package meudia

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/meu-dia")

	g.GET("", func(c *gin.Context) { // ?de=AAAA-MM-DD; sem isso, os últimos 90 dias
		r, err := s.Listar(c.Request.Context(), c.Query("de"))
		responder(c, http.StatusOK, r, err)
	})
	g.POST("/paradas", func(c *gin.Context) { // com id no corpo, muda a que já existe
		var in ParadaEntrada
		if httpx.Corpo(c, &in) {
			id, err := s.Gravar(c.Request.Context(), in)
			responder(c, http.StatusOK, gin.H{"id": id}, err)
		}
	})
	g.DELETE("/paradas/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Apagar(c.Request.Context(), id))
		}
	})
	g.POST("/modelos", func(c *gin.Context) {
		var in Modelo
		if httpx.Corpo(c, &in) {
			id, err := s.GravarModelo(c.Request.Context(), 0, in)
			responder(c, http.StatusCreated, gin.H{"id": id}, err)
		}
	})
	g.PUT("/modelos/:id", func(c *gin.Context) {
		var in Modelo
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			_, err := s.GravarModelo(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": id}, err)
		}
	})
	g.DELETE("/modelos/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.ApagarModelo(c.Request.Context(), id))
		}
	})
}

func responder(c *gin.Context, status int, r any, err error) {
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(status, r)
}
