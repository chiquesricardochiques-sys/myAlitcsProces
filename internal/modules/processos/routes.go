
package processos

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

// Register monta o módulo e registra suas rotas.
func Register(api *gin.RouterGroup, db *sql.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	controller := NewController(service)

	g := api.Group("/processos")

	g.POST("", controller.Insert)
	g.PUT("/:id", controller.Update)
	g.GET("", controller.ListAll)
	g.GET("/:id", controller.GetByID)
}
