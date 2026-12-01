package weeklyschedule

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

// GET /api/weekly-schedule[?projeto_id=1]
func (c *Controller) Semana(ctx *gin.Context) {
	projetoID, ok := queryProjeto(ctx)
	if !ok {
		return
	}
	semana, err := c.service.Semana(ctx.Request.Context(), projetoID)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, semana)
}

// GET /api/weekly-schedule/day/:date[?projeto_id=1]
// :date pode ser 2026-11-16 ou o número do dia (1 = segunda ... 7 = domingo).
func (c *Controller) Dia(ctx *gin.Context) {
	projetoID, ok := queryProjeto(ctx)
	if !ok {
		return
	}
	dia, err := c.service.Dia(ctx.Request.Context(), ctx.Param("date"), projetoID)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, dia)
}

// GET /api/weekly-schedule/summary[?projeto_id=1]
func (c *Controller) Resumo(ctx *gin.Context) {
	projetoID, ok := queryProjeto(ctx)
	if !ok {
		return
	}
	resumo, err := c.service.Resumo(ctx.Request.Context(), projetoID)
	if err != nil {
		c.fail(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, resumo)
}

// queryProjeto lê o filtro opcional ?projeto_id=. Ausente = 0 (todos os projetos).
func queryProjeto(ctx *gin.Context) (int64, bool) {
	raw := ctx.Query("projeto_id")
	if raw == "" {
		return 0, true
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": "projeto_id inválido"})
		return 0, false
	}
	return id, true
}

func (c *Controller) fail(ctx *gin.Context, err error) {
	if errors.Is(err, ErrDataInvalida) {
		ctx.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	log.Printf("[weekly_schedule] erro interno: %v", err)
	ctx.JSON(http.StatusInternalServerError, gin.H{"erro": "erro interno"})
}