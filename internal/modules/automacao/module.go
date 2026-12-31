package automacao

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/platform"
)

var _ platform.Module = (*Module)(nil)

// Faz um plugin reagir ao que acontece em outro, sem que um conheça o outro:
// escuta TODOS os eventos e aplica os gatilhos cadastrados no banco.
type Module struct {
	svc *Service
}

func NewModule(db *sql.DB, bus *events.Bus) *Module {
	return &Module{svc: NewService(NewRepository(db), bus)}
}

func (m *Module) Nome() string { return "automacao" }

func (m *Module) Register(api *gin.RouterGroup) {
	api.GET("/gatilhos", func(c *gin.Context) {
		lista, err := m.svc.Listar(c.Request.Context())
		if err != nil {
			c.JSON(500, gin.H{"erro": "erro interno"})
			return
		}
		c.JSON(200, lista)
	})
}

func (m *Module) Subscribe(bus *events.Bus) {
	bus.Subscribe(events.Todos, m.svc.Tratar)
}
