
package tarefas

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Register(api *gin.RouterGroup, db *sql.DB) {
	repository := NewRepository(db)
	service := NewService(repository)
	controller := NewController(service)

	// =====================================================
	// TAREFAS
	// =====================================================

	tarefas := api.Group("/tarefas")
	{
		tarefas.POST("", controller.CriarTarefa)
		tarefas.GET("", controller.ListarTarefas)
		tarefas.GET("/:tarefa_id", controller.BuscarTarefa)
		tarefas.PUT("/:tarefa_id", controller.AtualizarTarefa)
		tarefas.DELETE("/:tarefa_id", controller.ExcluirTarefa)
	}

	// =====================================================
	// RECURSOS
	// =====================================================

	recursos := api.Group("/recursos")
	{
		recursos.POST("", controller.CriarRecurso)
		recursos.GET("", controller.ListarRecursos)
		recursos.GET("/:recurso_id", controller.BuscarRecurso)
		recursos.PUT("/:recurso_id", controller.AtualizarRecurso)
		recursos.DELETE("/:recurso_id", controller.ExcluirRecurso)
	}

	// =====================================================
	// DICAS
	// =====================================================

	dicas := api.Group("/dicas")
	{
		dicas.POST("", controller.CriarDica)
		dicas.GET("", controller.ListarDicas)
		dicas.GET("/:dica_id", controller.BuscarDica)
		dicas.PUT("/:dica_id", controller.AtualizarDica)
		dicas.DELETE("/:dica_id", controller.ExcluirDica)
	}

	// =====================================================
	// AVALIAÇÕES
	// =====================================================

	avaliacoes := api.Group("/avaliacoes")
	{
		avaliacoes.POST("", controller.CriarAvaliacao)
		avaliacoes.GET("", controller.ListarAvaliacoes)
		avaliacoes.GET("/:avaliacao_id", controller.BuscarAvaliacao)
		avaliacoes.PUT("/:avaliacao_id", controller.AtualizarAvaliacao)
		avaliacoes.DELETE("/:avaliacao_id", controller.ExcluirAvaliacao)
	}
}
