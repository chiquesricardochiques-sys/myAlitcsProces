package aprendizado

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/httpx"
)

type Controller struct{ svc *Service }

func NewController(svc *Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) resumo(c *gin.Context) {
	r, err := h.svc.Resumo(c.Request.Context())
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) temas(c *gin.Context) {
	var pid uint64
	if v := c.Query("projeto_id"); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "projeto_id inválido"})
			return
		}
		pid = n
	}
	r, err := h.svc.Temas(c.Request.Context(), pid)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) tema(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	r, err := h.svc.Tema(c.Request.Context(), id)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) criarTema(c *gin.Context) {
	var in CriarTemaInput
	if !httpx.Corpo(c, &in) {
		return
	}
	r, err := h.svc.CriarTema(c.Request.Context(), in)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (h *Controller) atualizarTema(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in AtualizarTemaInput
	if !httpx.Corpo(c, &in) {
		return
	}
	r, err := h.svc.AtualizarTema(c.Request.Context(), id, in)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) excluirTema(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.ExcluirTema(c.Request.Context(), id); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Controller) perguntas(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in map[string]string
	if !httpx.Corpo(c, &in) {
		return
	}
	r, err := h.svc.SalvarPerguntas(c.Request.Context(), id, in)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

// Corpo e id → tema completo. Evita repetir o mesmo trecho 10 vezes.
func rota[T any](c *gin.Context, param string, f func(id uint64, in T) (*TemaCompleto, error), criado bool) {
	id, ok := httpx.ID(c, param)
	if !ok {
		return
	}
	var in T
	if !httpx.Corpo(c, &in) {
		return
	}
	r, err := f(id, in)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	if criado {
		c.JSON(http.StatusCreated, r)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) semCorpo(c *gin.Context, f func(id uint64) (*TemaCompleto, error)) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	r, err := f(id)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) criarBloco(c *gin.Context) {
	rota(c, "id", func(id uint64, in CriarBlocoInput) (*TemaCompleto, error) {
		return h.svc.CriarBloco(c.Request.Context(), id, in)
	}, true)
}

func (h *Controller) atualizarBloco(c *gin.Context) {
	rota(c, "id", func(id uint64, in AtualizarBlocoInput) (*TemaCompleto, error) {
		return h.svc.AtualizarBloco(c.Request.Context(), id, in)
	}, false)
}

func (h *Controller) excluirBloco(c *gin.Context) {
	h.semCorpo(c, func(id uint64) (*TemaCompleto, error) { return h.svc.ExcluirBloco(c.Request.Context(), id) })
}

func (h *Controller) criarTopico(c *gin.Context) {
	rota(c, "id", func(id uint64, in CriarTopicoInput) (*TemaCompleto, error) {
		return h.svc.CriarTopico(c.Request.Context(), id, in)
	}, true)
}

func (h *Controller) atualizarTopico(c *gin.Context) {
	rota(c, "id", func(id uint64, in AtualizarTopicoInput) (*TemaCompleto, error) {
		return h.svc.AtualizarTopico(c.Request.Context(), id, in)
	}, false)
}

func (h *Controller) excluirTopico(c *gin.Context) {
	h.semCorpo(c, func(id uint64) (*TemaCompleto, error) { return h.svc.ExcluirTopico(c.Request.Context(), id) })
}

func (h *Controller) criarItem(c *gin.Context) {
	rota(c, "id", func(id uint64, in CriarItemInput) (*TemaCompleto, error) {
		return h.svc.CriarItem(c.Request.Context(), id, in)
	}, true)
}

func (h *Controller) atualizarItem(c *gin.Context) {
	rota(c, "id", func(id uint64, in AtualizarItemInput) (*TemaCompleto, error) {
		return h.svc.AtualizarItem(c.Request.Context(), id, in)
	}, false)
}

func (h *Controller) excluirItem(c *gin.Context) {
	h.semCorpo(c, func(id uint64) (*TemaCompleto, error) { return h.svc.ExcluirItem(c.Request.Context(), id) })
}

func (h *Controller) remarcar(c *gin.Context) {
	rota(c, "id", func(id uint64, in RemarcarInput) (*TemaCompleto, error) {
		return h.svc.Remarcar(c.Request.Context(), id, c.Param("tipo"), in)
	}, false)
}

func (h *Controller) concluirEncontro(c *gin.Context) {
	rota(c, "id", func(id uint64, in ConcluirEncontroInput) (*TemaCompleto, error) {
		return h.svc.ConcluirEncontro(c.Request.Context(), id, c.Param("tipo"), in)
	}, false)
}

func (h *Controller) sessao(c *gin.Context) {
	rota(c, "id", func(id uint64, in SessaoInput) (*TemaCompleto, error) {
		return h.svc.RegistrarSessao(c.Request.Context(), id, in)
	}, true)
}

func (h *Controller) grade(c *gin.Context) {
	var tid uint64
	if v := c.Query("tema_id"); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "tema_id inválido"})
			return
		}
		tid = n
	}
	r, err := h.svc.Grade(c.Request.Context(), c.Query("de"), c.Query("ate"), tid)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Controller) criarHorario(c *gin.Context) {
	var in HorarioInput
	if !httpx.Corpo(c, &in) {
		return
	}
	id, err := h.svc.CriarHorario(c.Request.Context(), in)
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Controller) atualizarHorario(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	var in HorarioInput
	if !httpx.Corpo(c, &in) {
		return
	}
	if err := h.svc.AtualizarHorario(c.Request.Context(), id, in); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (h *Controller) excluirHorario(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.ExcluirHorario(c.Request.Context(), id); err != nil {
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
	var in MarcaInput
	if !httpx.Corpo(c, &in) {
		return
	}
	if err := h.svc.Marcar(c.Request.Context(), id, in); err != nil {
		httpx.Responder(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
