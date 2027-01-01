package frequencias

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/frequencias")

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
			responder(c, http.StatusOK, gin.H{"id": id}, s.Excluir(c.Request.Context(), "fr_frequencias", id, "frequência"))
		}
	})
	g.PUT("/habitos/:id", func(c *gin.Context) { // este hábito ajuda ou derruba
		var in struct {
			Efeito string `json:"efeito"`
		}
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			responder(c, http.StatusOK, gin.H{"id": id}, s.DizerEfeito(c.Request.Context(), id, in.Efeito))
		}
	})
	g.POST("/:id/momentos", func(c *gin.Context) { // com id no corpo, muda a que já existe
		var in Momento
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			m, err := s.Anotar(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": m}, err)
		}
	})
	g.DELETE("/momentos/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Excluir(c.Request.Context(), "fr_momentos", id, "registro"))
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
