package gatilhos

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Gatilhos: o que você viu, ouviu ou sentiu, e o que isso fez você pensar,
// sentir e fazer. Pode puxar um ou mais hábitos. Tabelas gt_*.
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "gatilhos" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
