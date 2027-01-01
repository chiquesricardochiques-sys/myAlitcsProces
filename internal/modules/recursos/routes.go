package recursos

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

func Routes(api *gin.RouterGroup, s *Service) {
	g := api.Group("/meus-recursos") // "/recursos" era da API antiga de projetos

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
		var in Entrada
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			_, err := s.Gravar(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": id}, err)
		}
	})
	g.PUT("/:id/nivel", func(c *gin.Context) { // nivel 0 tira o que foi marcado naquele dia
		var in Nivel
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			responder(c, http.StatusOK, gin.H{"id": id}, s.Marcar(c.Request.Context(), id, in))
		}
	})
	// o que comprar para evoluir
	g.GET("/planos", func(c *gin.Context) {
		l, err := s.Planos(c.Request.Context())
		responder(c, http.StatusOK, l, err)
	})
	g.POST("/planos", func(c *gin.Context) {
		var in Plano
		if httpx.Corpo(c, &in) {
			id, err := s.GravarPlano(c.Request.Context(), 0, in)
			responder(c, http.StatusCreated, gin.H{"id": id}, err)
		}
	})
	g.PUT("/planos/:id", func(c *gin.Context) { // passos e opções vão juntos
		var in Plano
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			_, err := s.GravarPlano(c.Request.Context(), id, in)
			responder(c, http.StatusOK, gin.H{"id": id}, err)
		}
	})
	g.POST("/planos/:id/comprar", func(c *gin.Context) { // o que comprou entra no cadastro
		var in struct {
			Data string `json:"data"`
		}
		if id, ok := httpx.ID(c, "id"); ok && httpx.Corpo(c, &in) {
			novo, err := s.Comprar(c.Request.Context(), id, in.Data)
			responder(c, http.StatusOK, gin.H{"recurso_id": novo}, err)
		}
	})
	g.DELETE("/planos/:id", func(c *gin.Context) {
		if id, ok := httpx.ID(c, "id"); ok {
			responder(c, http.StatusOK, gin.H{"id": id}, s.ExcluirPlano(c.Request.Context(), id))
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
