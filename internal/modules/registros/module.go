package registros

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Conteúdo dos 20 plugins. Cada plugin é uma definição no banco
// (tipos, campos, indicadores, eventos); este módulo executa todas.
type Module struct{ ctl *Controller }

func NewModule(db *sql.DB, bus *events.Bus) *Module {
	return &Module{ctl: NewController(NewService(NewRepository(db), bus))}
}

func (m *Module) Nome() string { return "registros" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.ctl) }

func (m *Module) Subscribe(bus *events.Bus) {}
