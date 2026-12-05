package recursos

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// =====================================================
// APOIO
// =====================================================

func responderErro(c *gin.Context, err error) {
	var erroNegocio *Erro

	if errors.As(err, &erroNegocio) {
		c.JSON(erroNegocio.Status, gin.H{"erro": erroNegocio.Mensagem})
		return
	}

	if traduzido := traduzirErroBanco(err); traduzido != nil {
		c.JSON(traduzido.Status, gin.H{"erro": traduzido.Mensagem})
		return
	}

	log.Printf("[recursos] erro interno: %v", err)

	c.JSON(http.StatusInternalServerError, gin.H{
		"erro": "Erro interno ao processar a solicitação",
	})
}

func lerJSON(c *gin.Context, destino any) bool {
	if err := c.ShouldBindJSON(destino); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido"})
		return false
	}
	return true
}

func obterID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": "ID inválido"})
		return 0, false
	}

	return id, true
}

// queryID lê um filtro numérico opcional. Ausente = 0.
func queryID(c *gin.Context, chave string) (int64, bool) {
	valor := c.Query(chave)
	if valor == "" {
		return 0, true
	}

	id, err := strconv.ParseInt(valor, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"erro": chave + " inválido"})
		return 0, false
	}

	return id, true
}

// =====================================================
// CATEGORIAS
// =====================================================

func (h *Handler) ListarCategorias(c *gin.Context) {
	dados, err := h.service.ListarCategorias(c.Request.Context(), c.Query("status"))
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarCategoria(c *gin.Context) {
	var in CategoriaInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarCategoria(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Categoria criada com sucesso", "dados": dados})
}

func (h *Handler) AtualizarCategoria(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in CategoriaInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarCategoria(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Categoria atualizada com sucesso", "dados": dados})
}

// =====================================================
// RECURSOS
// =====================================================

func (h *Handler) ListarRecursos(c *gin.Context) {
	categoriaID, ok := queryID(c, "categoria_id")
	if !ok {
		return
	}

	filtros := FiltrosRecurso{
		CategoriaID: categoriaID,
		Status:      c.Query("status"),
		Busca:       c.Query("q"),
	}

	dados, err := h.service.ListarRecursos(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarRecurso(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarRecurso(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarRecurso(c *gin.Context) {
	var in RecursoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarRecurso(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Recurso cadastrado com sucesso", "dados": dados})
}

func (h *Handler) AtualizarRecurso(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in RecursoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarRecurso(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Recurso atualizado com sucesso", "dados": dados})
}

func (h *Handler) ExcluirRecurso(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	if err := h.service.ExcluirRecurso(c.Request.Context(), id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Recurso excluído com sucesso"})
}

// =====================================================
// ITENS
// =====================================================

func (h *Handler) ListarItens(c *gin.Context) {
	recursoID, ok := queryID(c, "recurso_id")
	if !ok {
		return
	}

	filtros := FiltrosItem{
		RecursoID: recursoID,
		Estado:    c.Query("estado"),
	}

	if valor := c.Query("versao"); valor != "" {
		versao, err := strconv.Atoi(valor)
		if err != nil || versao < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"erro": "versao inválida"})
			return
		}
		filtros.Versao = versao
	}

	dados, err := h.service.ListarItens(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarItem(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarItem(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarItens(c *gin.Context) {
	var in ItemInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarItens(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Item(ns) cadastrado(s) com sucesso", "dados": dados})
}

func (h *Handler) AtualizarItem(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in ItemInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarItem(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Item atualizado com sucesso", "dados": dados})
}

func (h *Handler) AtualizarEstadoItem(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in EstadoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarEstadoItem(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

// =====================================================
// VÍNCULOS
// =====================================================

func (h *Handler) CriarVinculo(c *gin.Context) {
	var in VinculoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarVinculo(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Vínculo criado com sucesso", "dados": dados})
}

func (h *Handler) ListarVinculos(c *gin.Context) {
	var (
		filtros FiltrosVinculos
		ok      bool
	)

	if filtros.ProjetoID, ok = queryID(c, "projeto_id"); !ok {
		return
	}
	if filtros.ProcessoID, ok = queryID(c, "processo_id"); !ok {
		return
	}
	if filtros.TarefaID, ok = queryID(c, "tarefa_id"); !ok {
		return
	}
	if filtros.RecursoID, ok = queryID(c, "recurso_id"); !ok {
		return
	}
	if filtros.ItemID, ok = queryID(c, "item_id"); !ok {
		return
	}

	filtros.Nivel = c.Query("nivel")
	filtros.Status = c.Query("status")

	dados, err := h.service.ListarVinculos(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarVinculo(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarVinculo(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) AtualizarVinculo(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in VinculoAtualizarInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarVinculo(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Vínculo atualizado com sucesso", "dados": dados})
}

func (h *Handler) EncerrarVinculo(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.EncerrarVinculo(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Vínculo encerrado", "dados": dados})
}

func (h *Handler) ExcluirVinculo(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	if err := h.service.ExcluirVinculo(c.Request.Context(), id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Vínculo excluído com sucesso"})
}

// =====================================================
// OCORRÊNCIAS
// =====================================================

func (h *Handler) ListarOcorrencias(c *gin.Context) {
	var (
		filtros FiltrosOcorrencias
		ok      bool
	)

	if filtros.RecursoID, ok = queryID(c, "recurso_id"); !ok {
		return
	}
	if filtros.ItemID, ok = queryID(c, "item_id"); !ok {
		return
	}

	filtros.Status = c.Query("status")
	filtros.Tipo = c.Query("tipo")
	filtros.Prioridade = c.Query("prioridade")

	dados, err := h.service.ListarOcorrencias(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarOcorrencia(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarOcorrencia(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarOcorrencia(c *gin.Context) {
	var in OcorrenciaInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarOcorrencia(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Ocorrência registrada", "dados": dados})
}

func (h *Handler) AtualizarOcorrencia(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in OcorrenciaAtualizarInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarOcorrencia(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Ocorrência atualizada com sucesso", "dados": dados})
}

func (h *Handler) AtualizarStatusOcorrencia(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in StatusOcorrenciaInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarStatusOcorrencia(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

// =====================================================
// GASTOS
// =====================================================

func (h *Handler) ListarGastos(c *gin.Context) {
	var (
		filtros FiltrosGastos
		ok      bool
	)

	if filtros.RecursoID, ok = queryID(c, "recurso_id"); !ok {
		return
	}
	if filtros.ItemID, ok = queryID(c, "item_id"); !ok {
		return
	}
	if filtros.OcorrenciaID, ok = queryID(c, "ocorrencia_id"); !ok {
		return
	}
	if filtros.ContaID, ok = queryID(c, "conta_id"); !ok {
		return
	}

	filtros.Tipo = c.Query("tipo")

	dados, err := h.service.ListarGastos(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarGasto(c *gin.Context) {
	var in GastoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarGasto(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Gasto registrado", "dados": dados})
}

func (h *Handler) ExcluirGasto(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	if err := h.service.ExcluirGasto(c.Request.Context(), id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Gasto excluído com sucesso"})
}

func (h *Handler) ResumoGastos(c *gin.Context) {
	recursoID, ok := queryID(c, "recurso_id")
	if !ok {
		return
	}

	dados, err := h.service.ResumoGastos(c.Request.Context(), recursoID)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}