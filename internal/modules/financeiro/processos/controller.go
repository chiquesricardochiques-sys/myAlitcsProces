package processos

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProcessosFinanceiroController struct {
	Service *ProcessosFinanceiroService
}

func NewProcessosFinanceiroController(svc *ProcessosFinanceiroService) *ProcessosFinanceiroController {
	return &ProcessosFinanceiroController{Service: svc}
}

func processosID(c *gin.Context, param string) (int64, error) {
	return strconv.ParseInt(c.Param(param), 10, 64)
}

func processosErro(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{
		"success": false,
		"message": err.Error(),
	})
}

// =========================================================
// FINANCEIRO
// =========================================================

func (ctrl *ProcessosFinanceiroController) BuscarFinanceiro(c *gin.Context) {
	id, err := processosID(c, "processo_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	result, err := ctrl.Service.BuscarFinanceiro(id)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

func (ctrl *ProcessosFinanceiroController) AtualizarFinanceiro(c *gin.Context) {
	id, err := processosID(c, "processo_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	var req AtualizarFinanceiroProcessoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		processosErro(c, err)
		return
	}

	if err := ctrl.Service.AtualizarFinanceiro(id, req); err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "financeiro atualizado",
	})
}

// =========================================================
// CONTAS
// =========================================================

func (ctrl *ProcessosFinanceiroController) ListarContas(c *gin.Context) {
	id, err := processosID(c, "processo_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	result, err := ctrl.Service.ListarContas(id)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

func (ctrl *ProcessosFinanceiroController) CriarConta(c *gin.Context) {
	id, err := processosID(c, "processo_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	var req CriarContaProcessoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		processosErro(c, err)
		return
	}

	contaID, err := ctrl.Service.CriarConta(id, req)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"id":      contaID,
		"message": "conta criada",
	})
}

func (ctrl *ProcessosFinanceiroController) BuscarConta(c *gin.Context) {
	id, err := processosID(c, "conta_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	result, err := ctrl.Service.BuscarConta(id)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

func (ctrl *ProcessosFinanceiroController) ExcluirConta(c *gin.Context) {
	id, err := processosID(c, "conta_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	if err := ctrl.Service.ExcluirConta(id); err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "conta excluída",
	})
}

// =========================================================
// PARCELAS
// =========================================================

func (ctrl *ProcessosFinanceiroController) ListarParcelas(c *gin.Context) {
	id, err := processosID(c, "conta_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	result, err := ctrl.Service.ListarParcelas(id)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

func (ctrl *ProcessosFinanceiroController) CriarParcela(c *gin.Context) {
	id, err := processosID(c, "conta_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	var req CriarParcelaProcessoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		processosErro(c, err)
		return
	}

	parcelaID, err := ctrl.Service.CriarParcela(id, req)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"id":      parcelaID,
		"message": "parcela criada",
	})
}

// =========================================================
// PAGAMENTOS
// =========================================================

func (ctrl *ProcessosFinanceiroController) CriarPagamento(c *gin.Context) {
	id, err := processosID(c, "parcela_id")
	if err != nil {
		processosErro(c, err)
		return
	}

	var req CriarPagamentoProcessoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		processosErro(c, err)
		return
	}

	pagamentoID, err := ctrl.Service.CriarPagamento(id, req)
	if err != nil {
		processosErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"id":      pagamentoID,
		"message": "pagamento registrado",
	})
}
