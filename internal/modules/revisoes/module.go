package revisoes

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Revisão dos plugins: o meio dia para olhar os plugins um por um e as relações
// entre eles. Tabelas rp_*. Só lê a tabela plugins. A agenda mostra as datas
// lendo rp_revisoes direto (internal/horarios/store.go).
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "revisoes" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
