package fixedexpenses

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
	var in DespesaFixaInput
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
	var in DespesaFixaInput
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

// ListAll aceita filtros opcionais pela query string (ex.: ?status=ativo).
func (c *Controller) ListAll(ctx *gin.Context) {
	filtros := map[string]string{
		"categoria":     ctx.Query("categoria"),
		"periodicidade": ctx.Query("periodicidade"),
		"status":        ctx.Query("status"),
	}
	list, err := c.service.ListAll(ctx.Request.Context(), filtros)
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

func (c *Controller) Delete(ctx *gin.Context) {
	id, ok := parseID(ctx)
	if !ok {
		return
	}
	if err := c.service.Delete(ctx.Request.Context(), id); err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensagem": "registro removido"})
}

func parseID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "id inválido"})
		return 0, false
	}
	return id, true
}

func (c *Controller) fail(ctx *gin.Context, err error) {
	var v *ValidacaoError
	switch {
	case errors.As(err, &v):
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": v.Msg})
	case errors.Is(err, ErrNaoEncontrado):
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
	default:
		log.Printf("[fixed_expenses] erro interno: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
	}
}
