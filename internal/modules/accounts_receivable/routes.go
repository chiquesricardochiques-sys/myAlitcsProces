package accountsreceivable

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

// Register monta o módulo (repository -> service -> controller)
// e registra as rotas dele no grupo recebido do router central.
func Register(api *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	controller := NewController(service)

	g := api.Group("/accounts-receivable")
	g.POST("", controller.Insert)
	g.GET("", controller.ListAll)
	g.GET("/:id", controller.GetByID)
	g.PUT("/:id", controller.Update)
	g.DELETE("/:id", controller.Delete)
}
