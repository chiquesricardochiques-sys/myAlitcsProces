package colaboradores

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

	log.Printf("[colaboradores] erro interno: %v", err)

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
// COLABORADORES
// =====================================================

func (h *Handler) ListarColaboradores(c *gin.Context) {
	filtros := FiltrosColaborador{
		Status: c.Query("status"),
		Busca:  c.Query("q"),
	}

	dados, err := h.service.ListarColaboradores(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarColaborador(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarColaborador(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarColaborador(c *gin.Context) {
	var in ColaboradorInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarColaborador(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Colaborador cadastrado com sucesso", "dados": dados})
}

func (h *Handler) AtualizarColaborador(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in ColaboradorInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarColaborador(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Colaborador atualizado com sucesso", "dados": dados})
}

func (h *Handler) ExcluirColaborador(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	if err := h.service.ExcluirColaborador(c.Request.Context(), id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Colaborador excluído com sucesso"})
}

// =====================================================
// ANÁLISES
// =====================================================

func (h *Handler) ListarAnalises(c *gin.Context) {
	colaboradorID, ok := queryID(c, "colaborador_id")
	if !ok {
		return
	}

	filtros := FiltrosAnalise{
		ColaboradorID: colaboradorID,
		Busca:         c.Query("q"),
	}

	dados, err := h.service.ListarAnalises(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarAnalise(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarAnalise(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarAnalise(c *gin.Context) {
	var in AnaliseInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarAnalise(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Análise registrada com sucesso", "dados": dados})
}

func (h *Handler) AtualizarAnalise(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in AnaliseCampos
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarAnalise(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Análise atualizada com sucesso", "dados": dados})
}

func (h *Handler) ExcluirAnalise(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	if err := h.service.ExcluirAnalise(c.Request.Context(), id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Análise excluída com sucesso"})
}

// =====================================================
// RELAÇÕES
// =====================================================

func (h *Handler) ListarRelacoes(c *gin.Context) {
	var (
		filtros FiltrosRelacao
		ok      bool
	)

	if filtros.ColaboradorID, ok = queryID(c, "colaborador_id"); !ok {
		return
	}
	if filtros.ProjetoID, ok = queryID(c, "projeto_id"); !ok {
		return
	}
	if filtros.ProcessoID, ok = queryID(c, "processo_id"); !ok {
		return
	}
	if filtros.TarefaID, ok = queryID(c, "tarefa_id"); !ok {
		return
	}

	filtros.Nivel = c.Query("nivel")
	filtros.Status = c.Query("status")

	dados, err := h.service.ListarRelacoes(c.Request.Context(), filtros)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) BuscarRelacao(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	dados, err := h.service.BuscarRelacao(c.Request.Context(), id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) CriarRelacao(c *gin.Context) {
	var in RelacaoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.CriarRelacao(c.Request.Context(), in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensagem": "Vínculo criado com sucesso", "dados": dados})
}

func (h *Handler) AtualizarRelacao(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in RelacaoCampos
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarRelacao(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Vínculo atualizado com sucesso", "dados": dados})
}

func (h *Handler) AtualizarStatusRelacao(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	var in StatusRelacaoInput
	if !lerJSON(c, &in) {
		return
	}

	dados, err := h.service.AtualizarStatusRelacao(c.Request.Context(), id, in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": dados})
}

func (h *Handler) ExcluirRelacao(c *gin.Context) {
	id, ok := obterID(c)
	if !ok {
		return
	}

	if err := h.service.ExcluirRelacao(c.Request.Context(), id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": "Vínculo excluído com sucesso"})
}