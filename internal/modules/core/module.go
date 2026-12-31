package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

type Module struct {
	repo *Repository
	ctl  *Controller
}

func NewModule(db *sql.DB, bus *events.Bus) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, bus)

	return &Module{repo: repo, ctl: NewController(svc)}
}

func (m *Module) Nome() string { return "nucleo" }

func (m *Module) Register(api *gin.RouterGroup) {
	Routes(api, m.ctl)
}

// O núcleo guarda no banco tudo que acontece (de qualquer plugin):
// é o histórico do projeto e a base da jornada.
func (m *Module) Subscribe(bus *events.Bus) {
	bus.Subscribe(events.Todos, func(ctx context.Context, e events.Event) {
		var dados []byte
		if e.Dados != nil {
			dados, _ = json.Marshal(e.Dados)
		}

		if err := m.repo.InserirEvento(ctx, e.ProjetoID, e.Tipo, e.Origem, e.RegistroID, dados); err != nil {
			log.Printf("nucleo: não foi possível salvar o evento %q: %v", e.Tipo, err)
		}
	})
}
