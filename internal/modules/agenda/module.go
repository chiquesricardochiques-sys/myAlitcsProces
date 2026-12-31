package agenda

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Minha agenda: o que você tem que fazer, com dia e hora. Confere choque de
// horário com a grade de estudo (e a grade de estudo confere com ela). Tabelas ag_*.
type Module struct{ ctl *Controller }

func NewModule(db *sql.DB) *Module { return &Module{ctl: NewController(NewService(db))} }

func (m *Module) Nome() string { return "agenda" }

func (m *Module) Register(api *gin.RouterGroup) { Routes(api, m.ctl) }

func (m *Module) Subscribe(bus *events.Bus) {}
