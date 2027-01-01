package frequencias

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Frequências: o clima de dentro, que dura um tempo (preguiça, animado...), cada
// vez que você marcou em qual está, e se cada hábito ajuda ou derruba. Tabelas fr_*.
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "frequencias" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
