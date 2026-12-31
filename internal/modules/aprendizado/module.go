package aprendizado

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Aparelho de aprendizado: ferramenta separada do My Life (tabelas ap_*),
// ligada a um projeto só se você quiser (ap_temas.projeto_id).
type Module struct{ ctl *Controller }

func NewModule(db *sql.DB) *Module {
	return &Module{ctl: NewController(NewService(NewRepository(db)))}
}

func (m *Module) Nome() string { return "aprendizado" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.ctl) }

func (m *Module) Subscribe(bus *events.Bus) {}
