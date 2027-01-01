package gatilhos

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/meus-gatilhos") // "/gatilhos" já é da automação

	g.GET("", func(c *gin.Context) {
		l, err := s.Listar(c.Request.Context())
		responder(c, http.StatusOK, l, err)
	})
	g.POST("", func(c *gin.Context) {
		var in Entrada
		if httpx.Corpo(c, &in) {
			id, err := s.Gravar(c.Request.Context(), 0, in)
			responder(c, http.StatusCreated, gin.H{"id": id}, err)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in Entrada
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			_, err := s.Gravar(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": id}, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Excluir(c.Request.Context(), "gt_gatilhos", id, "gatilho"))
		}
	})
	g.POST("/:id/vezes", func(c *gin.Context) { // com id no corpo, muda a que já existe
		var in Vez
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			vez, err := s.Anotar(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": vez}, err)
		}
	})
	g.DELETE("/vezes/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Excluir(c.Request.Context(), "gt_vezes", id, "registro"))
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
