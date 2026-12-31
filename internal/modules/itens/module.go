package itens

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Estrutura simples e comum: faz os 20 plugins já nascerem usáveis.
// Um plugin que ganhar tabelas próprias sai daqui e vira seu próprio módulo.
type Module struct {
	ctl *Controller
}

func NewModule(db *sql.DB, bus *events.Bus) *Module {
	repo := NewRepository(db)
	return &Module{ctl: NewController(NewService(repo, bus))}
}

func (m *Module) Nome() string { return "itens" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.ctl) }

func (m *Module) Subscribe(bus *events.Bus) {}
