
package dashboard

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Register(api *gin.RouterGroup, db *sql.DB) {
	repository := NewRepository(db)
	service := NewService(repository)
	handler := NewHandler(service)

	api.GET("/dashboard", handler.GetDashboard)
}
