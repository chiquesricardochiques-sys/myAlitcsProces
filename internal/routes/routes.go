package routes

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"

	financeiroDashboard "projects-api/internal/modules/financeiro/dashboard"
	financeiroProcessos "projects-api/internal/modules/financeiro/processos"
	financeiroProjetos "projects-api/internal/modules/financeiro/projetos"
	financeiroTarefas "projects-api/internal/modules/financeiro/tarefas"

	accountspayable "projects-api/internal/modules/accounts_payable"
	accountsreceivable "projects-api/internal/modules/accounts_receivable"
	"projects-api/internal/modules/collaborators"
	"projects-api/internal/modules/dashboard"
	fixedexpenses "projects-api/internal/modules/fixed_expenses"
	fixedpayables "projects-api/internal/modules/fixed_payables"
	fixedreceivables "projects-api/internal/modules/fixed_receivables"
	"projects-api/internal/modules/investments"
	"projects-api/internal/modules/investors"
	"projects-api/internal/modules/partnerships"
	"projects-api/internal/modules/processos"
	"projects-api/internal/modules/programacao"
	"projects-api/internal/modules/projects"
	"projects-api/internal/modules/sponsors"
	"projects-api/internal/modules/subscriptions"
	"projects-api/internal/modules/tarefas"

	weeklySchedule "projects-api/internal/modules/weekly_schedule"



	recursos "projects-api/internal/modules/recurssos"


	colagoradores "projects-api/internal/modules/colagoradores"

	analisevenda "projects-api/internal/modules/analis_venda"

)

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func Setup(db *sql.DB) *gin.Engine {
	router := gin.Default()
	router.Use(cors())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	api := router.Group("/api")

	// Financeiro de projetos
	financeiroProjetos.Register(api, db)

	// Financeiro de processos
	financeiroProcessos.Register(api, db)

	// Financeiro de tarefas
	financeiroTarefas.Register(api, db)

	// Dashboard financeiro (NOVO)
	// GET /api/financeiro/dashboard, /resumo e /vencimentos
	financeiroDashboard.Register(api, db)

	// Trabalho
	projects.Register(api, db)
	processos.Register(api, db)
	programacao.Register(api, db)
	weeklySchedule.Register(api, db)
	dashboard.Register(api, db) // dashboard de projetos (GET /api/dashboard)

	// Tarefas
	tarefas.Register(api, db)

	// Pessoas e relacionamentos
	colagoradores.Register(api, db)
	collaborators.Register(api, db)
	partnerships.Register(api, db)
	sponsors.Register(api, db)
	investors.Register(api, db)
	investments.Register(api, db)

	// Gestão financeira
	accountsreceivable.Register(api, db)
	accountspayable.Register(api, db)
	fixedreceivables.Register(api, db)
	fixedpayables.Register(api, db)
	fixedexpenses.Register(api, db)
	subscriptions.Register(api, db)


	// ANÁLISE DE VENDAS
	analisevenda.RegisterRoutes(api, db)

	// Recursos
	recursos.Register(api, db)
	return router
}