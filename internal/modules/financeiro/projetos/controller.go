package projetos

import (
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

	if err != nil || id == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "ID inválido",
		})
		return 0, false
	}

	return id, true
}

func parseQueryID(ctx *gin.Context, param string) (uint64, bool) {
	valor := ctx.Query(param)

	if valor == "" {
		return 0, true
	}

	id, err := strconv.ParseUint(valor, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": param + " inválido",
		})
		return 0, false
	}

	return id, true
}

// =====================================================
// CONTAS
// =====================================================

func (c *Controller) CriarConta(ctx *gin.Context) {
	var req CriarContaRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	id, err := c.Service.CriarConta(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"mensagem": "Conta criada com sucesso",
		"id":       id,
	})
}

func (c *Controller) BuscarConta(ctx *gin.Context) {
	id, ok := parseID(ctx, "conta_id")
	if !ok {
		return
	}

	conta, err := c.Service.BuscarConta(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"erro": "Conta não encontrada",
		})
		return
	}

	ctx.JSON(http.StatusOK, conta)
}

func (c *Controller) ListarContas(ctx *gin.Context) {
	filtro := FiltroContas{}

	var ok bool

	filtro.ProjetoID, ok = parseQueryID(ctx, "projeto_id")
	if !ok {
		return
	}

	filtro.ProcessoID, ok = parseQueryID(ctx, "processo_id")
	if !ok {
		return
	}

	filtro.TarefaID, ok = parseQueryID(ctx, "tarefa_id")
	if !ok {
		return
	}

	contas, err := c.Service.ListarContas(ctx.Request.Context(), filtro)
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
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Conta excluída com sucesso",
	})
}

// =====================================================
// PARCELAS
// =====================================================

func (c *Controller) CriarParcela(ctx *gin.Context) {
	id, ok := parseID(ctx, "conta_id")
	if !ok {
		return
	}

	var req CriarParcelaRequest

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

// =====================================================
// PAGAMENTOS
// =====================================================

func (c *Controller) RegistrarPagamento(ctx *gin.Context) {
	id, ok := parseID(ctx, "parcela_id")
	if !ok {
		return
	}

	var req CriarPagamentoRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}

	pagamentoID, err := c.Service.RegistrarPagamento(
		ctx.Request.Context(),
		id,
		req,
	)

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

// =====================================================
// RESUMO
// =====================================================

func (c *Controller) BuscarResumo(ctx *gin.Context) {
	projetoID, ok := parseQueryID(ctx, "projeto_id")
	if !ok {
		return
	}

	resumo, err := c.Service.BuscarResumo(
		ctx.Request.Context(),
		projetoID,
	)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resumo)
}

// =====================================================
// MOVIMENTAÇÕES
// =====================================================

func (c *Controller) ListarMovimentacoes(ctx *gin.Context) {
	projetoID, ok := parseQueryID(ctx, "projeto_id")
	if !ok {
		return
	}

	filtro := FiltroMovimentacoes{
		ProjetoID: projetoID,
		Tipo:      ctx.Query("tipo"),
	}

	movimentacoes, err := c.Service.ListarMovimentacoes(
		ctx.Request.Context(),
		filtro,
	)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, movimentacoes)
}

// =====================================================
// RESUMO FINANCEIRO POR PROCESSO
// =====================================================

func (c *Controller) BuscarResumoProcesso(ctx *gin.Context) {
	processoID, ok := parseID(ctx, "processo_id")
	if !ok {
		return
	}

	resumo, err := c.Service.BuscarResumoProcesso(
		ctx.Request.Context(),
		processoID,
	)

	if err != nil {
		if err.Error() == "processo não encontrado" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"erro": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, resumo)
}

func (c *Controller) BuscarResumoFinanceiroTarefa(ctx *gin.Context) {
	tarefaID, ok := parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	resumo, err := c.Service.BuscarResumoFinanceiroTarefa(
		ctx.Request.Context(),
		tarefaID,
	)

	if err != nil {
		if err.Error() == "tarefa não encontrada" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"erro": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"erro": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, resumo)
}