package itens

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

type Controller struct {
	svc *Service
}

func NewController(svc *Service) *Controller {
	return &Controller{svc: svc}
}

// GET /projetos/:id/plugins/:slug/itens?status=
func (c *Controller) Listar(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	r, err := c.svc.Listar(ctx.Request.Context(), id, ctx.Param("slug"), ctx.Query("status"))
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// POST /projetos/:id/plugins/:slug/itens
func (c *Controller) Criar(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	var in CriarInput
	if !httpx.Corpo(ctx, &in) {
		return
	}

	r, err := c.svc.Criar(ctx.Request.Context(), id, ctx.Param("slug"), in)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, r)
}

// PUT /itens/:item_id
func (c *Controller) Atualizar(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "item_id")
	if !ok {
		return
	}

	var in AtualizarInput
	if !httpx.Corpo(ctx, &in) {
		return
	}

	r, err := c.svc.Atualizar(ctx.Request.Context(), id, in)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// DELETE /itens/:item_id
func (c *Controller) Excluir(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "item_id")
	if !ok {
		return
	}

	if err := c.svc.Excluir(ctx.Request.Context(), id); err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
