package recursos

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Recursos: o que você tem (microfone, celular, carro...) e em que nível cada
// coisa está. Tabelas rc_*. Não tem ligação com a tabela `recursos` antiga.
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "recursos" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
