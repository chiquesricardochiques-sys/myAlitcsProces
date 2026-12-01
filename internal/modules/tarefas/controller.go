
package tarefas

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
	return &Controller{
		Service: service,
	}
}

// =========================================================
// HELPERS
// =========================================================

func (c *Controller) parseID(ctx *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param(param), 10, 64)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "ID inválido",
		})
		return 0, false
	}

	return id, true
}

func responderErro(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrado),
		errors.Is(err, ErrRegistroNaoEncontrado):
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})

	case errors.Is(err, ErrProcessoObrigatorio),
		errors.Is(err, ErrProcessoInexistente),
		errors.Is(err, ErrNomeObrigatorio),
		errors.Is(err, ErrTituloObrigatorio),
		errors.Is(err, ErrConteudoObrigatorio),
		errors.Is(err, ErrAnaliseObrigatoria),
		errors.Is(err, ErrNomeMuitoLongo),
		errors.Is(err, ErrTituloMuitoLongo),
		errors.Is(err, ErrStatusTarefaInvalido),
		errors.Is(err, ErrPrioridadeInvalida),
		errors.Is(err, ErrPrazoInvalido),
		errors.Is(err, ErrStatusRecursoInvalido),
		errors.Is(err, ErrStatusDicaInvalido),
		errors.Is(err, ErrDataAvaliacaoInvalida):

		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})

	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"erro": "Erro interno do servidor",
		})
	}
}

func obterProcessoID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Query("processo_id"), 10, 64)

	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "processo_id inválido",
		})
		return 0, false
	}

	return id, true
}

// =========================================================
// TAREFAS
// =========================================================

func (c *Controller) CriarTarefa(ctx *gin.Context) {
	var input TarefaInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.InsertTarefa(ctx.Request.Context(), input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, item)
}

func (c *Controller) ListarTarefas(ctx *gin.Context) {
	processoID, ok := obterProcessoID(ctx)
	if !ok {
		return
	}

	itens, err := c.Service.ListTarefas(ctx.Request.Context(), processoID)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, itens)
}

func (c *Controller) BuscarTarefa(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	item, err := c.Service.GetTarefa(ctx.Request.Context(), id)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) AtualizarTarefa(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	var input TarefaInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.UpdateTarefa(ctx.Request.Context(), id, input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) ExcluirTarefa(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "tarefa_id")
	if !ok {
		return
	}

	if err := c.Service.DeleteTarefa(ctx.Request.Context(), id); err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Tarefa excluída",
	})
}

// =========================================================
// RECURSOS
// =========================================================

func (c *Controller) CriarRecurso(ctx *gin.Context) {
	var input RecursoInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.InsertRecurso(ctx.Request.Context(), input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, item)
}

func (c *Controller) ListarRecursos(ctx *gin.Context) {
	processoID, ok := obterProcessoID(ctx)
	if !ok {
		return
	}

	itens, err := c.Service.ListRecursos(ctx.Request.Context(), processoID)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, itens)
}

func (c *Controller) BuscarRecurso(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "recurso_id")
	if !ok {
		return
	}

	item, err := c.Service.GetRecurso(ctx.Request.Context(), id)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) AtualizarRecurso(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "recurso_id")
	if !ok {
		return
	}

	var input RecursoInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.UpdateRecurso(ctx.Request.Context(), id, input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) ExcluirRecurso(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "recurso_id")
	if !ok {
		return
	}

	if err := c.Service.DeleteRecurso(ctx.Request.Context(), id); err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Recurso excluído",
	})
}

// =========================================================
// DICAS
// =========================================================

func (c *Controller) CriarDica(ctx *gin.Context) {
	var input DicaInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.InsertDica(ctx.Request.Context(), input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, item)
}

func (c *Controller) ListarDicas(ctx *gin.Context) {
	processoID, ok := obterProcessoID(ctx)
	if !ok {
		return
	}

	itens, err := c.Service.ListDicas(ctx.Request.Context(), processoID)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, itens)
}

func (c *Controller) BuscarDica(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "dica_id")
	if !ok {
		return
	}

	item, err := c.Service.GetDica(ctx.Request.Context(), id)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) AtualizarDica(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "dica_id")
	if !ok {
		return
	}

	var input DicaInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.UpdateDica(ctx.Request.Context(), id, input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) ExcluirDica(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "dica_id")
	if !ok {
		return
	}

	if err := c.Service.DeleteDica(ctx.Request.Context(), id); err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Dica excluída",
	})
}

// =========================================================
// AVALIAÇÕES
// =========================================================

func (c *Controller) CriarAvaliacao(ctx *gin.Context) {
	var input AvaliacaoInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.InsertAvaliacao(ctx.Request.Context(), input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, item)
}

func (c *Controller) ListarAvaliacoes(ctx *gin.Context) {
	processoID, ok := obterProcessoID(ctx)
	if !ok {
		return
	}

	itens, err := c.Service.ListAvaliacoes(ctx.Request.Context(), processoID)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, itens)
}

func (c *Controller) BuscarAvaliacao(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "avaliacao_id")
	if !ok {
		return
	}

	item, err := c.Service.GetAvaliacao(ctx.Request.Context(), id)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) AtualizarAvaliacao(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "avaliacao_id")
	if !ok {
		return
	}

	var input AvaliacaoInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "Dados inválidos"})
		return
	}

	item, err := c.Service.UpdateAvaliacao(ctx.Request.Context(), id, input)
	if err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) ExcluirAvaliacao(ctx *gin.Context) {
	id, ok := c.parseID(ctx, "avaliacao_id")
	if !ok {
		return
	}

	if err := c.Service.DeleteAvaliacao(ctx.Request.Context(), id); err != nil {
		responderErro(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"mensagem": "Avaliação excluída",
	})
}
