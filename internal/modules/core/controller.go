package core

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

type Controller struct {
	svc *Service
}

func NewController(svc *Service) *Controller {
	return &Controller{svc: svc}
}

// GET /inicio — tudo que a capa precisa, numa chamada.
func (c *Controller) Inicio(ctx *gin.Context) {
	r, err := c.svc.Inicio(ctx.Request.Context())
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// GET /jornada/etapas
func (c *Controller) Etapas(ctx *gin.Context) {
	r, err := c.svc.Etapas(ctx.Request.Context())
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// GET /plugins
func (c *Controller) Plugins(ctx *gin.Context) {
	r, err := c.svc.Plugins(ctx.Request.Context())
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// GET /plugins/:slug
func (c *Controller) Plugin(ctx *gin.Context) {
	r, err := c.svc.Plugin(ctx.Request.Context(), ctx.Param("slug"))
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// GET /projetos
func (c *Controller) ListarProjetos(ctx *gin.Context) {
	r, err := c.svc.ListarProjetos(ctx.Request.Context())
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// POST /projetos
func (c *Controller) CriarProjeto(ctx *gin.Context) {
	var in CriarProjetoInput
	if !httpx.Corpo(ctx, &in) {
		return
	}

	r, err := c.svc.CriarProjeto(ctx.Request.Context(), in)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusCreated, r)
}

// GET /projetos/:id
func (c *Controller) BuscarProjeto(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	r, err := c.svc.Projeto(ctx.Request.Context(), id)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// PUT /projetos/:id
func (c *Controller) AtualizarProjeto(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	var in AtualizarProjetoInput
	if !httpx.Corpo(ctx, &in) {
		return
	}

	r, err := c.svc.AtualizarProjeto(ctx.Request.Context(), id, in)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// DELETE /projetos/:id
func (c *Controller) ExcluirProjeto(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	if err := c.svc.ExcluirProjeto(ctx.Request.Context(), id); err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

// PUT /projetos/:id/etapa
func (c *Controller) MudarEtapa(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	var in EtapaInput
	if !httpx.Corpo(ctx, &in) {
		return
	}

	r, err := c.svc.MudarEtapa(ctx.Request.Context(), id, in.Etapa)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// POST /projetos/:id/plugins/:slug
func (c *Controller) LigarPlugin(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	r, err := c.svc.LigarPlugin(ctx.Request.Context(), id, ctx.Param("slug"))
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// DELETE /projetos/:id/plugins/:slug
func (c *Controller) DesligarPlugin(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	r, err := c.svc.DesligarPlugin(ctx.Request.Context(), id, ctx.Param("slug"))
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}

// GET /projetos/:id/eventos?limite=50
func (c *Controller) Eventos(ctx *gin.Context) {
	id, ok := httpx.ID(ctx, "id")
	if !ok {
		return
	}

	limite, _ := strconv.Atoi(ctx.Query("limite"))

	r, err := c.svc.Eventos(ctx.Request.Context(), id, limite)
	if err != nil {
		httpx.Responder(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, r)
}
