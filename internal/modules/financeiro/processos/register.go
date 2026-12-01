package processos

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.RouterGroup, db *sql.DB) {
	RegistrarModuloProcessosFinanceiro(router, db)
}

func RegistrarModuloProcessosFinanceiro(router *gin.RouterGroup, db *sql.DB) {
	repository := NewProcessosFinanceiroRepository(db)
	service := NewProcessosFinanceiroService(repository)
	controller := NewProcessosFinanceiroController(service)

	RegistrarProcessosFinanceiro(router, controller)
}