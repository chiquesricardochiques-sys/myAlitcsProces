package programacao

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Insert(ctx *gin.Context) {
	var in ProgramacaoInput
	if err := ctx.ShouldBindJSON(&in); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}
	p, err := c.service.Insert(ctx.Request.Context(), in)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, p)
}

func (c *Controller) Update(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}
	var in ProgramacaoInput
	if err := ctx.ShouldBindJSON(&in); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return
	}
	p, err := c.service.Update(ctx.Request.Context(), id, in)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, p)
}

// ListAll aceita ?projeto_id= &processo_id= &dia_semana=
func (c *Controller) ListAll(ctx *gin.Context) {
	projetoID, ok := queryInt(ctx, "projeto_id")
	if !ok {
		return
	}
	processoID, ok := queryInt(ctx, "processo_id")
	if !ok {
		return
	}
	dia, ok := queryInt(ctx, "dia_semana")
	if !ok {
		return
	}

	list, err := c.service.ListAll(ctx.Request.Context(), Filtro{
		ProjetoID:  projetoID,
		ProcessoID: processoID,
		DiaSemana:  int(dia),
	})
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, list)
}

// ListDia: GET /programacao/dia/:dia
func (c *Controller) ListDia(ctx *gin.Context) {
	dia, err := strconv.Atoi(ctx.Param("dia"))
	if err != nil || dia < 1 || dia > 7 {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": ErrDiaInvalido.Error()})
		return
	}
	list, err := c.service.ListAll(ctx.Request.Context(), Filtro{DiaSemana: dia})
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, list)
}

func (c *Controller) GetByID(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}
	p, err := c.service.GetByID(ctx.Request.Context(), id)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, p)
}

// Conflitos: GET /programacao/conflitos?dia_semana=1&hora_inicio=09:30&duracao_minutos=60[&ignorar_id=3]
func (c *Controller) Conflitos(ctx *gin.Context) {
	dia, ok := queryInt(ctx, "dia_semana")
	if !ok {
		return
	}
	duracao, ok := queryInt(ctx, "duracao_minutos")
	if !ok {
		return
	}
	ignorarID, ok := queryInt(ctx, "ignorar_id")
	if !ok {
		return
	}

	res, err := c.service.VerificarConflitos(
		ctx.Request.Context(), int(dia), ctx.Query("hora_inicio"), int(duracao), ignorarID)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, res)
}

func (c *Controller) Delete(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}
	if err := c.service.Delete(ctx.Request.Context(), id); err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensagem": "programação removida"})
}

func parseID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "id inválido"})
		return 0, false
	}
	return id, true
}

// queryInt lê um número opcional da query string.
// Ausente = 0 (sem filtro). Inválido = responde 400 e retorna ok=false.
func queryInt(ctx *gin.Context, key string) (int64, bool) {
	raw := ctx.Query(key)
	if raw == "" {
		return 0, true
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": key + " inválido"})
		return 0, false
	}
	return n, true
}

func (c *Controller) fail(ctx *gin.Context, err error) {
	var conflito *ConflitoError
	if errors.As(err, &conflito) {
		ctx.JSON(http.StatusConflict, gin.H{
			"erro":      conflito.Error(),
			"conflitos": conflito.Conflitos,
		})
		return
	}

	switch {
	case errors.Is(err, ErrProjetoObrigatorio),
		errors.Is(err, ErrProcessoObrigatorio),
		errors.Is(err, ErrDiaInvalido),
		errors.Is(err, ErrHoraInvalida),
		errors.Is(err, ErrDuracaoInvalida),
		errors.Is(err, ErrPassaMeiaNoite),
		errors.Is(err, ErrStatusInvalido):
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})

	case errors.Is(err, ErrProjetoNaoEncontrado),
		errors.Is(err, ErrProcessoNaoEncontrado),
		errors.Is(err, ErrNaoEncontrado):
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})

	default:
		log.Printf("[programacao] erro interno: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
	}
}