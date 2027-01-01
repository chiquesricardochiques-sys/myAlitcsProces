package router

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
	"gestor-api/internal/httpx"
	"gestor-api/internal/modules/agenda"
	"gestor-api/internal/modules/aprendizado"
	"gestor-api/internal/modules/automacao"
	"gestor-api/internal/modules/colaboradores"
	"gestor-api/internal/modules/competencias"
	"gestor-api/internal/modules/core"
	"gestor-api/internal/modules/frequencias"
	"gestor-api/internal/modules/gatilhos"
	"gestor-api/internal/modules/habitos"
	"gestor-api/internal/modules/meudia"
	"gestor-api/internal/modules/painel"
	"gestor-api/internal/modules/recursos"
	"gestor-api/internal/modules/registros"
	"gestor-api/internal/modules/revisoes"
	"gestor-api/internal/platform"
)

func Setup(db *sql.DB) *gin.Engine {
	r := gin.Default()
	r.Use(httpx.CORS())

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "banco indisponível"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	bus := events.New()

	// A ordem importa: o núcleo grava o histórico antes da automação reagir.
	// Um plugin com regras próprias complexas pode virar um módulo dedicado:
	// implemente platform.Module e acrescente aqui. Nada mais muda.
	modulos := []platform.Module{
		core.NewModule(db, bus),
		registros.NewModule(db, bus),
		automacao.NewModule(db, bus),
		aprendizado.NewModule(db),                                              // ferramenta separada: tabelas ap_*
		competencias.NewModule(db), agenda.NewModule(db), painel.NewModule(db), // competências (cp_*) e painel da capa (só leitura)
		habitos.NewModule(db),       // hábitos: tabelas hb_*
		frequencias.NewModule(db),   // frequências: tabelas fr_*
		gatilhos.NewModule(db),      // gatilhos: tabelas gt_*
		meudia.NewModule(db),        // a análise diária: tabelas md_*
		recursos.NewModule(db),      // o que você tem e em que nível está: tabelas rc_*
		colaboradores.NewModule(db), // as pessoas que ajudam você: tabela cb_colaboradores
		revisoes.NewModule(db),      // o meio dia para rever os plugins: tabelas rp_*
	}

	api := r.Group("/api")

	for _, m := range modulos {
		m.Subscribe(bus)
		m.Register(api)
	}

	return r
}
