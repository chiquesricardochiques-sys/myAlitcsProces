
package tarefas

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	Service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{Service: service}
}

func parseID(ctx *gin.Context, param string) (uint64, bool) {
	id, err := strconv.ParseUint(ctx.Param(param), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
		return 0, false
	}

	return id, true
}

// =========================================================
// LISTAR TAREFAS DO PROCESSO
// =========================================================

func (c *Controller) ListTarefas(ctx *gin.Context) {
	processoID, err := strconv.ParseUint(ctx.Query("processo_id"), 10, 64)

	if err != nil || processoID == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "processo_id inválido",
		})
		return
	}

	tarefas, err := c.Service.ListTarefas(
		ctx.Request.Context(),
		processoID,
	)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, tarefas)
}

// =========================================================
// FINANCEIRO DA TAREFA
// =========================================================

func (c *Controller) BuscarFinanceiro(ctx *gin.Context) {
	id, ok := parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	financeiro, err := c.Service.BuscarFinanceiro(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, financeiro)
}

func (c *Controller) AtualizarFinanceiro(ctx *gin.Context) {
	id, ok := parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	var req AtualizarFinanceiroTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	if err := c.Service.AtualizarFinanceiro(ctx.Request.Context(), id, req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Financeiro atualizado com sucesso",
	})
}

// =========================================================
// CONTAS
// =========================================================

func (c *Controller) CriarConta(ctx *gin.Context) {
	id, ok := parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	var req CriarContaTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	contaID, err := c.Service.CriarConta(ctx.Request.Context(), id, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"mensagem": "Conta criada com sucesso",
		"id":       contaID,
	})
}

func (c *Controller) BuscarConta(ctx *gin.Context) {
	id, ok := parseID(ctx, "conta_id")
	if !ok {
		return
	}

	conta, err := c.Service.BuscarConta(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, conta)
}

func (c *Controller) ListarContas(ctx *gin.Context) {
	id, ok := parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	contas, err := c.Service.ListarContas(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, contas)
}

func (c *Controller) ExcluirConta(ctx *gin.Context) {
	id, ok := parseID(ctx, "conta_id")
	if !ok {
		return
	}

	if err := c.Service.ExcluirConta(ctx.Request.Context(), id); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Conta excluída com sucesso",
	})
}

// =========================================================
// PARCELAS
// =========================================================

func (c *Controller) CriarParcela(ctx *gin.Context) {
	id, ok := parseID(ctx, "conta_id")
	if !ok {
		return
	}

	var req CriarParcelaTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	parcelaID, err := c.Service.CriarParcela(ctx.Request.Context(), id, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"mensagem": "Parcela criada com sucesso",
		"id":       parcelaID,
	})
}

func (c *Controller) ListarParcelas(ctx *gin.Context) {
	id, ok := parseID(ctx, "conta_id")
	if !ok {
		return
	}

	parcelas, err := c.Service.ListarParcelas(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, parcelas)
}

// =========================================================
// PAGAMENTOS
// =========================================================

func (c *Controller) RegistrarPagamento(ctx *gin.Context) {
	id, ok := parseID(ctx, "parcela_id")
	if !ok {
		return
	}

	var req RegistrarPagamentoTarefaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	pagamentoID, err := c.Service.RegistrarPagamento(ctx.Request.Context(), id, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"mensagem": "Pagamento registrado com sucesso",
		"id":       pagamentoID,
	})
}

func (c *Controller) ListarPagamentos(ctx *gin.Context) {
	id, ok := parseID(ctx, "parcela_id")
	if !ok {
		return
	}

	pagamentos, err := c.Service.ListarPagamentos(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, pagamentos)
}

// =========================================================
// ROTAS
// =========================================================

func Register(api *gin.RouterGroup, db *sql.DB) {
	repository := NewRepository(db)
	service := NewService(repository)
	controller := NewController(service)

	financeiro := api.Group("/financeiro/tarefas")
	{
		// Listagem de tarefas
		financeiro.GET("/listar", controller.ListTarefas)

		// Financeiro da tarefa
		financeiro.GET("/:tarefa_id", controller.BuscarFinanceiro)
		financeiro.PUT("/:tarefa_id", controller.AtualizarFinanceiro)

		// Contas
		financeiro.GET("/:tarefa_id/contas", controller.ListarContas)
		financeiro.POST("/:tarefa_id/contas", controller.CriarConta)

		financeiro.GET("/contas/:conta_id", controller.BuscarConta)
		financeiro.DELETE("/contas/:conta_id", controller.ExcluirConta)

		// Parcelas
		financeiro.GET("/contas/:conta_id/parcelas", controller.ListarParcelas)
		financeiro.POST("/contas/:conta_id/parcelas", controller.CriarParcela)

		// Pagamentos
		financeiro.POST("/parcelas/:parcela_id/pagamentos", controller.RegistrarPagamento)
		financeiro.GET("/parcelas/:parcela_id/pagamentos", controller.ListarPagamentos)
	}
}
