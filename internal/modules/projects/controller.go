package projects

import (
	"errors"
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
	var in ProjectInput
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
	var in ProjectInput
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

func (c *Controller) ListAll(ctx *gin.Context) {
	list, err := c.service.ListAll(ctx.Request.Context())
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

func parseID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "id inválido"})
		return 0, false
	}
	return id, true
}

func (c *Controller) fail(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNomeObrigatorio):
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
	case errors.Is(err, ErrNaoEncontrado):
		ctx.JSON(http.StatusNotFound, gin.H{"erro": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
	}
}
