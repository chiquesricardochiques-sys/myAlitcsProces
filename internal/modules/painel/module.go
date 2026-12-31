package painel

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Painel da capa: só lê (projetos, estudo e competências) e devolve o que pede
// a sua atenção, ordenado por urgência. Não cria tabelas.
type Module struct{ ctl *Controller }

func NewModule(db *sql.DB) *Module { return &Module{ctl: NewController(NewService(db))} }

func (m *Module) Nome() string { return "painel" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.ctl) }

func (m *Module) Subscribe(bus *events.Bus) {}
