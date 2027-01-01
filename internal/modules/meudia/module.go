package meudia

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Meu dia: a análise diária. O dia é o cabeçalho; dentro dele, as paradas de
// início, durante e fim. Tabelas md_*. O que se marca numa parada conta também
// nas frequências, nos gatilhos e nos hábitos.
type Module struct{ svc *Service }

func NewModule(db *sql.DB) *Module { return &Module{svc: NewService(db)} }

func (m *Module) Nome() string { return "meudia" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.svc) }

func (m *Module) Subscribe(bus *events.Bus) {}
