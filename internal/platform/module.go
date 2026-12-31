// Package platform: o contrato que todo plugin dedicado segue.
//
// O núcleo e o módulo genérico de itens já seguem este contrato. Quando um
// plugin ganhar tabelas e regras próprias (ex.: financas), ele vira um pacote
// em internal/modules/<slug> que implementa Module e é adicionado à lista em
// internal/router/router.go — nada mais precisa mudar.
package platform

import (
	"github.com/gin-gonic/gin"

	"gestor-api/internal/events"
)

type Module interface {
	// Nome do módulo (slug do plugin, ou "nucleo").
	Nome() string

	// Registra as rotas em /api.
	Register(api *gin.RouterGroup)

	// Escuta eventos de outros plugins. Pode ficar vazio.
	Subscribe(bus *events.Bus)
}
