package colaboradores

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/meus-colaboradores") // "/colaboradores" era da API antiga de projetos

	g.GET("", func(c *gin.Context) {
		l, err := s.Listar(c.Request.Context())
		responder(c, http.StatusOK, l, err)
	})
	g.POST("", func(c *gin.Context) {
		in := Entrada{Ativo: true} // quem entra agora está com você, a não ser que diga o contrário
		if httpx.Corpo(c, &in) {
			id, err := s.Gravar(c.Request.Context(), 0, in)
			responder(c, http.StatusCreated, gin.H{"id": id}, err)
		}
	})
	g.POST("/varios", func(c *gin.Context) { // só os nomes; o resto se conta depois
		var in struct {
			Nomes []string `json:"nomes"`
		}
		if httpx.Corpo(c, &in) {
			r, err := s.Varios(c.Request.Context(), in.Nomes)
			responder(c, http.StatusCreated, r, err)
		}
	})
	g.PUT("/:id", func(c *gin.Context) {
		in := Entrada{Ativo: true}
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			_, err := s.Gravar(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": id}, err)
		}
	})
	g.DELETE("/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Excluir(c.Request.Context(), id))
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
