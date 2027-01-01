package habitos

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/habitos")

	g.GET("", func(c *gin.Context) {
		l, err := s.Listar(c.Request.Context(), 0)
		if err != nil {
			httpx.Responder(c, err)
			return
		}
		c.JSON(http.StatusOK, l)
	})
	g.POST("", func(c *gin.Context) {
		var in Entrada
		if !httpx.Corpo(c, &in) {
			return
		}
		id, err := s.Criar(c.Request.Context(), in)
		if err != nil {
			httpx.Responder(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	})
	g.PUT("/:id", comCorpo(s.Atualizar))
	g.DELETE("/:id", semCorpo(s.Excluir))
	g.PUT("/:id/historia", comCorpo(s.GravarHistoria))
	g.POST("/:id/formado", comCorpo(s.Formar))
	g.POST("/:id/agenda", comCorpo(s.LigarAgenda))
	g.POST("/:id/registros", comCorpo(s.Registrar)) // com id no corpo, muda o que já existe
	g.DELETE("/registros/:id", semCorpo(s.ApagarRegistro))
}

func comCorpo[T any](f func(context.Context, uint64, T) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in T
		id, ok := httpx.ID(c, "id")
		if !ok || !httpx.Corpo(c, &in) {
			return
		}
		responder(c, f(c.Request.Context(), id, in))
	}
}

func semCorpo(f func(context.Context, uint64) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, f(c.Request.Context(), id))
		}
	}
}

func responder(c *gin.Context, err error) {
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
