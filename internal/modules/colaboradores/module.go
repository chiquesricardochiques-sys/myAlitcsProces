package colaboradores

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Colaboradores: as pessoas que trabalham com você ou ajudam você.
// Tabela cb_colaboradores. Não tem ligação com a tabela `colaboradores` antiga.
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "colaboradores" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
