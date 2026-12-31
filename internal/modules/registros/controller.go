package registros

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

type Controller struct{ svc *Service }

func NewController(svc *Service) *Controller { return &Controller{svc: svc} }

// GET /projetos/:id/plugins/:slug — a tela inteira do plugin
func (c *Controller) Tela(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}
	r, err := c.svc.Tela(ctx.Request.Context(), id, ctx.Param("slug"))
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// GET /projetos/:id/pendentes — sugestões e valores previstos aguardando a pessoa
func (c *Controller) Pendentes(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}
	r, err := c.svc.Pendentes(ctx.Request.Context(), id)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// POST /projetos/:id/plugins/:slug/registros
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

// PUT /registros/:registro_id
func (c *Controller) Atualizar(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "registro_id")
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

// POST /registros/:registro_id/aceitar
func (c *Controller) Aceitar(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "registro_id")
	if !ok {
		return
	}
	r, err := c.svc.Aceitar(ctx.Request.Context(), id)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// DELETE /registros/:registro_id  (também serve para dispensar uma sugestão)
func (c *Controller) Excluir(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "registro_id")
	if !ok {
		return
	}
	if err := c.svc.Excluir(ctx.Request.Context(), id); err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
