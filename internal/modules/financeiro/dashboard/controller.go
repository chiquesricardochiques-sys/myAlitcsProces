package dashboard

import (
	"errors"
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

// Lê um inteiro opcional da query string. Vazio = 0.
func parseQueryUint(ctx *gin.Context, nome string) (uint64, bool) {
	valor := ctx.Query(nome)

	if valor == "" {
		return 0, true
	}

	n, err := strconv.ParseUint(valor, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": nome + " inválido",
		})
		return 0, false
	}

	return n, true
}

func responderErro(ctx *gin.Context, err error) {
	if errors.Is(err, ErrProjetoNaoEncontrado) {
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
		return
	}

	ctx.JSON(http.StatusInternalServerError, gin.H{"erro": err.Error()})
}

// GET /financeiro/dashboard?projeto_id=&meses=&dias=
func (c *Controller) BuscarDashboard(ctx *gin.Context) {
	projetoID, ok := parseQueryUint(ctx, "projeto_id")
	if !ok {
		return
	}

	meses, ok := parseQueryUint(ctx, "meses")
	if !ok {
		return
	}

	dias, ok := parseQueryUint(ctx, "dias")
	if !ok {
		return
	}

	dados, err := c.Service.Dashboard(ctx.Request.Context(), FiltroDashboard{
		ProjetoID:      projetoID,
		Meses:          int(meses),
		DiasVencimento: int(dias),
	})
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dados)
}

// GET /financeiro/dashboard/resumo?projeto_id=
func (c *Controller) BuscarResumo(ctx *gin.Context) {
	projetoID, ok := parseQueryUint(ctx, "projeto_id")
	if !ok {
		return
	}

	resumo, err := c.Service.Resumo(ctx.Request.Context(), projetoID)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, resumo)
}

// GET /financeiro/dashboard/vencimentos?projeto_id=&dias=
func (c *Controller) ListarVencimentos(ctx *gin.Context) {
	projetoID, ok := parseQueryUint(ctx, "projeto_id")
	if !ok {
		return
	}

	dias, ok := parseQueryUint(ctx, "dias")
	if !ok {
		return
	}

	lista, err := c.Service.Vencimentos(
		ctx.Request.Context(),
		projetoID,
		int(dias),
	)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, lista)
}
