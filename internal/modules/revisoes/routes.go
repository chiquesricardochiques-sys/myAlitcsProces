package revisoes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/revisoes-plugins")

	g.GET("", func(c *gin.Context) {
		l, err := s.Listar(c.Request.Context())
		responder(c, http.StatusOK, l, err)
	})
	g.POST("", func(c *gin.Context) { // uma ou várias de uma vez, tudo ou nada
		var in struct {
			Revisoes []Entrada `json:"revisoes"`
		}
		if httpx.Corpo(c, &in) {
			ids, err := s.Criar(c.Request.Context(), in.Revisoes)
			responder(c, http.StatusCreated, gin.H{"ids": ids}, err)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		var in Entrada
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Atualizar(c.Request.Context(), id, in))
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Excluir(c.Request.Context(), id))
		}
	})
	g.PUT("/:id/plugins/:slug", func(c *gin.Context) { // o que a pessoa viu neste plugin
		var in Olhar
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Anotar(c.Request.Context(), id, c.Param("slug"), in))
		}
	})
	g.PUT("/:id/fim", func(c *gin.Context) { // terminar, ou reabrir
		var in Fim
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Terminar(c.Request.Context(), id, in))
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
