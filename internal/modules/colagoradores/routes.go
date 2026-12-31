package colaboradores

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Register(api *gin.RouterGroup, db *sql.DB) {
	repository := NewRepository(db)
	service := NewService(repository)
	h := NewHandler(service)

	colaboradores := api.Group("/colaboradores")
	{
		colaboradores.GET("", h.ListarColaboradores)
		colaboradores.GET("/:id", h.BuscarColaborador)
		colaboradores.POST("", h.CriarColaborador)
		colaboradores.PUT("/:id", h.AtualizarColaborador)
		colaboradores.DELETE("/:id", h.ExcluirColaborador)
	}

	analises := api.Group("/colaboradores-analises")
	{
		analises.GET("", h.ListarAnalises)
		analises.GET("/:id", h.BuscarAnalise)
		analises.POST("", h.CriarAnalise)
		analises.PUT("/:id", h.AtualizarAnalise)
		analises.DELETE("/:id", h.ExcluirAnalise)
	}

	relacoes := api.Group("/colaboradores-relacoes")
	{
		relacoes.GET("", h.ListarRelacoes)
		relacoes.GET("/:id", h.BuscarRelacao)
		relacoes.POST("", h.CriarRelacao)
		relacoes.PUT("/:id", h.AtualizarRelacao)
		relacoes.PATCH("/:id/status", h.AtualizarStatusRelacao)
		relacoes.DELETE("/:id", h.ExcluirRelacao)
	}
}