package competencias

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

type Controller struct{ svc *Service }

func NewController(svc *Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) visao(c *gin.Context) {
	r, err := h.svc.Visao(c.Request.Context())
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) plugins(c *gin.Context) {
	r, err := h.svc.Plugins(c.Request.Context())
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) avaliar(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in AvaliarInput
	if !httpx.Corpo(c, &in) {
		return
	}
	if err := h.svc.Avaliar(c.Request.Context(), id, in); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Controller) atualizar(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in AtualizarInput
	if !httpx.Corpo(c, &in) {
		return
	}
	if err := h.svc.Atualizar(c.Request.Context(), id, in); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Controller) criar(c *gin.Context) {
	var in CriarInput
	if !httpx.Corpo(c, &in) {
		return
	}
	id, err := h.svc.Criar(c.Request.Context(), in)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Controller) excluir(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Excluir(c.Request.Context(), id); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Controller) desenvolver(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	tema, criado, err := h.svc.Desenvolver(c.Request.Context(), id)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	status := http.StatusOK
	if criado {
		status = http.StatusCreated
	}
	c.JSON(status, gin.H{"tema_id": tema, "criado": criado})
}
