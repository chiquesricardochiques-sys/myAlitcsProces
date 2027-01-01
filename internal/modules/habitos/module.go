package habitos

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Hábitos: os que você tem, o que acontece em cada vez (tempo, sentimento,
// pensamento) e como estão os que você quer criar ou quebrar. Tabelas hb_*.
// Só encosta na agenda quando o hábito foi colocado nela (compromisso_id).
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "habitos" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
