package programacao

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

	g := api.Group("/programacao")
	g.POST("", controller.Insert)
	g.GET("", controller.ListAll)
	g.GET("/conflitos", controller.Conflitos)
	g.GET("/dia/:dia", controller.ListDia)
	g.GET("/:id", controller.GetByID)
	g.PUT("/:id", controller.Update)
	g.DELETE("/:id", controller.Delete)
}