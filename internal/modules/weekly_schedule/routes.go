package weeklyschedule

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

// Register monta o módulo (repository -> service -> controller)
// e registra as rotas dele no grupo recebido do router central.
// Módulo somente de consulta: só rotas GET.
func Register(api *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	controller := NewController(service)

	g := api.Group("/weekly-schedule")
	g.GET("", controller.Semana)
	g.GET("/day/:date", controller.Dia)
	g.GET("/summary", controller.Resumo)
}