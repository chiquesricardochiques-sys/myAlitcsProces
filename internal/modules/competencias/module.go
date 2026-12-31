package competencias

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Minhas competências: trabalho em mim mesmo, com revisão a longo prazo e o
// quanto cada competência pesa no potencial de cada plugin. Tabelas cp_*.
type Module struct{ ctl *Controller }

func NewModule(db *sql.DB) *Module { return &Module{ctl: NewController(NewService(db))} }

func (m *Module) Nome() string { return "competencias" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.ctl) }

func (m *Module) Subscribe(bus *events.Bus) {}
