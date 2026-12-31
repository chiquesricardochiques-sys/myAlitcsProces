package agenda

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Controller struct{ svc *Service }

func NewController(svc *Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) semana(c *gin.Context) {
	r, err := h.svc.Semana(c.Request.Context(), c.Query("de"), c.Query("ate"))
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

// GET /agenda/conflitos?data=&inicio_min=&duracao_min=&repete=&ate=&ignorar_id=
func (h *Controller) conflitos(c *gin.Context) {
	ini, _ := strconv.Atoi(c.Query("inicio_min"))
	dur, _ := strconv.Atoi(c.Query("duracao_min"))
	ig, _ := strconv.ParseUint(c.Query("ignorar_id"), 10, 64)
	cand := horarios.Candidato{
		Data: c.Query("data"), Repete: c.Query("repete") == "true", Ate: c.Query("ate"),
		InicioMin: ini, DuracaoMin: dur,
	}
	if ig > 0 {
		cand.IgnorarOrigem, cand.IgnorarID = horarios.OrigemAgenda, ig
		if o := c.Query("ignorar_origem"); o != "" {
			cand.IgnorarOrigem = o
		}
	}
	r, err := h.svc.Conflitos(c.Request.Context(), cand)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) obter(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	r, err := h.svc.Obter(c.Request.Context(), id)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) criar(c *gin.Context) {
	var in Entrada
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

func (h *Controller) atualizar(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in Entrada
	if !httpx.Corpo(c, &in) {
		return
	}
	if err := h.svc.Atualizar(c.Request.Context(), id, in); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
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

func (h *Controller) marcar(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in MarcaEntrada
	if !httpx.Corpo(c, &in) {
		return
	}
	if err := h.svc.Marcar(c.Request.Context(), id, in); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
