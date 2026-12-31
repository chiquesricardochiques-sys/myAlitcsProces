package aprendizado

import "github.com/gin-gonic/gin"

func Routes(api *gin.RouterGroup, h *Controller) {
	a := api.Group("/aprender")

	a.GET("/resumo", h.resumo)

	a.GET("/temas", h.temas)
	a.POST("/temas", h.criarTema)
	a.GET("/temas/:id", h.tema)
	a.PUT("/temas/:id", h.atualizarTema)
	a.DELETE("/temas/:id", h.excluirTema)
	a.PUT("/temas/:id/perguntas", h.perguntas)

	a.POST("/temas/:id/blocos", h.criarBloco)
	a.PUT("/blocos/:id", h.atualizarBloco)
	a.DELETE("/blocos/:id", h.excluirBloco)

	a.POST("/blocos/:id/topicos", h.criarTopico)
	a.PUT("/topicos/:id", h.atualizarTopico)
	a.DELETE("/topicos/:id", h.excluirTopico)

	a.POST("/topicos/:id/itens", h.criarItem)
	a.PUT("/itens/:id", h.atualizarItem)
	a.DELETE("/itens/:id", h.excluirItem)

	a.PUT("/temas/:id/encontros/:tipo", h.remarcar)
	a.POST("/temas/:id/encontros/:tipo/concluir", h.concluirEncontro)

	a.POST("/temas/:id/sessoes", h.sessao)

	a.GET("/grade", h.grade)
	a.POST("/grade", h.criarHorario)
	a.PUT("/grade/:id", h.atualizarHorario)
	a.DELETE("/grade/:id", h.excluirHorario)
	a.POST("/grade/:id/marcar", h.marcar)
}
