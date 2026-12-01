
package processos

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

// Insert cria um processo.
func (c *Controller) Insert(ctx *gin.Context) {
	var in ProcessoInput

	if err := ctx.ShouldBindJSON(&in); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "JSON inválido",
		})
		return
	}

	p, err := c.service.Insert(ctx.Request.Context(), in)
	if err != nil {
		c.fail(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, p)
}

// Update atualiza um processo.
func (c *Controller) Update(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}

	var in ProcessoInput

	if err := ctx.ShouldBindJSON(&in); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "JSON inválido",
		})
		return
	}

	p, err := c.service.Update(ctx.Request.Context(), id, in)
	if err != nil {
		c.fail(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, p)
}

// ListAll lista processos.
// Filtro opcional: ?projeto_id=1
func (c *Controller) ListAll(ctx *gin.Context) {
	var projetoID int64

	if raw := ctx.Query("projeto_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)

		if err != nil || id <= 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"erro": "projeto_id inválido",
			})
			return
		}

		projetoID = id
	}

	list, err := c.service.ListAll(ctx.Request.Context(), projetoID)
	if err != nil {
		c.fail(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, list)
}

// GetByID busca um processo.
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

// parseID valida o ID da rota.
func parseID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": "id inválido",
		})
		return 0, false
	}

	return id, true
}

// fail centraliza os erros do módulo.
func (c *Controller) fail(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNomeObrigatorio),
		errors.Is(err, ErrNomeMuitoLongo),
		errors.Is(err, ErrProjetoObrigatorio),
		errors.Is(err, ErrClassificacaoLonga),
		errors.Is(err, ErrStatusInvalido):

		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro": err.Error(),
		})

	case errors.Is(err, ErrProjetoNaoEncontrado),
		errors.Is(err, ErrNaoEncontrado):

		ctx.JSON(http.StatusNotFound, gin.H{
			"erro": err.Error(),
		})

	default:
		log.Printf("[processos] erro interno: %v", err)

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"erro": "erro interno",
		})
	}
}
