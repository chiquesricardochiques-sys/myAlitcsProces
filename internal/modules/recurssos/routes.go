package recursos

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

// Se a rota antiga /recursos (módulo velho ligado a processo) ainda estiver
// registrada no router, troque para "/recursos-crud" até removê-la.
const rotaRecursos = "/recursosApi"

func Register(api *gin.RouterGroup, db *sql.DB) {
	repository := NewRepository(db)
	service := NewService(repository)
	h := NewHandler(service)

	categorias := api.Group("/recursos-categorias")
	{
		categorias.GET("", h.ListarCategorias)
		categorias.POST("", h.CriarCategoria)
		categorias.PUT("/:id", h.AtualizarCategoria)
	}

	recursos := api.Group(rotaRecursos)
	{
		recursos.GET("", h.ListarRecursos)
		recursos.GET("/:id", h.BuscarRecurso)
		recursos.POST("", h.CriarRecurso)
		recursos.PUT("/:id", h.AtualizarRecurso)
		recursos.DELETE("/:id", h.ExcluirRecurso)
	}

	itens := api.Group("/recursos-itens")
	{
		itens.GET("", h.ListarItens)
		itens.GET("/:id", h.BuscarItem)
		itens.POST("", h.CriarItens)
		itens.PUT("/:id", h.AtualizarItem)
		itens.PATCH("/:id/estado", h.AtualizarEstadoItem)
	}

	vinculos := api.Group("/recursos-vinculos")
	{
		vinculos.POST("", h.CriarVinculo)
		vinculos.GET("", h.ListarVinculos)
		vinculos.GET("/:id", h.BuscarVinculo)
		vinculos.PUT("/:id", h.AtualizarVinculo)
		vinculos.PATCH("/:id/encerrar", h.EncerrarVinculo)
		vinculos.DELETE("/:id", h.ExcluirVinculo)
	}

	ocorrencias := api.Group("/recursos-ocorrencias")
	{
		ocorrencias.GET("", h.ListarOcorrencias)
		ocorrencias.GET("/:id", h.BuscarOcorrencia)
		ocorrencias.POST("", h.CriarOcorrencia)
		ocorrencias.PUT("/:id", h.AtualizarOcorrencia)
		ocorrencias.PATCH("/:id/status", h.AtualizarStatusOcorrencia)
	}

	gastos := api.Group("/recursos-gastos")
	{
		gastos.GET("", h.ListarGastos)
		gastos.GET("/resumo", h.ResumoGastos)
		gastos.POST("", h.CriarGasto)
		gastos.DELETE("/:id", h.ExcluirGasto)
	}
}