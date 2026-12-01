package projetos

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func dataValida(data string) bool {
	_, err := time.Parse("2006-01-02", data)
	return err == nil
}

func formaPagamentoValida(forma string) bool {
	switch forma {
	case "dinheiro", "pix", "transferencia", "cartao", "boleto", "outro":
		return true
	default:
		return false
	}
}

// =====================================================
// CONTAS
// =====================================================

func (s *Service) CriarConta(
	ctx context.Context,
	req CriarContaRequest,
) (uint64, error) {
	if req.ProjetoID == 0 {
		return 0, errors.New("projeto_id é obrigatório")
	}

	if req.Tipo != "pagar" && req.Tipo != "receber" {
		return 0, errors.New("tipo deve ser pagar ou receber")
	}

	req.Descricao = strings.TrimSpace(req.Descricao)
	if req.Descricao == "" {
		return 0, errors.New("descrição é obrigatória")
	}

	if req.ValorTotal <= 0 {
		return 0, errors.New("valor total deve ser maior que zero")
	}

	if req.QuantidadeParcelas < 1 {
		return 0, errors.New("quantidade de parcelas inválida")
	}

	if req.DataEmissao != nil && strings.TrimSpace(*req.DataEmissao) != "" {
		if !dataValida(*req.DataEmissao) {
			return 0, errors.New("data de emissão inválida")
		}
	} else {
		req.DataEmissao = nil
	}

	if req.ProcessoID != nil && *req.ProcessoID == 0 {
		return 0, errors.New("processo_id inválido")
	}

	if req.TarefaID != nil && *req.TarefaID == 0 {
		return 0, errors.New("tarefa_id inválido")
	}

	if err := s.Repo.ValidarVinculo(
		ctx,
		req.ProjetoID,
		req.ProcessoID,
		req.TarefaID,
	); err != nil {
		return 0, err
	}

	return s.Repo.CriarConta(ctx, req)
}

func (s *Service) BuscarConta(
	ctx context.Context,
	id uint64,
) (*Conta, error) {
	if id == 0 {
		return nil, errors.New("ID inválido")
	}

	return s.Repo.BuscarConta(ctx, id)
}

func (s *Service) ListarContas(
	ctx context.Context,
	filtro FiltroContas,
) ([]Conta, error) {
	if filtro.ProjetoID == 0 &&
		filtro.ProcessoID == 0 &&
		filtro.TarefaID == 0 {
		return nil, errors.New("informe projeto_id, processo_id ou tarefa_id")
	}

	return s.Repo.ListarContas(ctx, filtro)
}

func (s *Service) ExcluirConta(
	ctx context.Context,
	id uint64,
) error {
	if id == 0 {
		return errors.New("ID inválido")
	}

	return s.Repo.ExcluirConta(ctx, id)
}

// =====================================================
// PARCELAS
// =====================================================

func (s *Service) CriarParcela(
	ctx context.Context,
	contaID uint64,
	req CriarParcelaRequest,
) (uint64, error) {
	if contaID == 0 {
		return 0, errors.New("conta inválida")
	}

	if req.NumeroParcela < 1 {
		return 0, errors.New("número da parcela inválido")
	}

	if req.Valor <= 0 {
		return 0, errors.New("valor da parcela deve ser maior que zero")
	}

	if !dataValida(req.DataVencimento) {
		return 0, errors.New("data de vencimento inválida")
	}

	if _, err := s.Repo.BuscarConta(ctx, contaID); err != nil {
		return 0, errors.New("conta não encontrada")
	}

	return s.Repo.CriarParcela(ctx, contaID, req)
}

func (s *Service) ListarParcelas(
	ctx context.Context,
	contaID uint64,
) ([]Parcela, error) {
	if contaID == 0 {
		return nil, errors.New("conta inválida")
	}

	if _, err := s.Repo.BuscarConta(ctx, contaID); err != nil {
		return nil, errors.New("conta não encontrada")
	}

	return s.Repo.ListarParcelas(ctx, contaID)
}

// =====================================================
// PAGAMENTOS
// =====================================================

func (s *Service) RegistrarPagamento(
	ctx context.Context,
	parcelaID uint64,
	req CriarPagamentoRequest,
) (uint64, error) {
	if parcelaID == 0 {
		return 0, errors.New("parcela inválida")
	}

	if req.ValorPago <= 0 {
		return 0, errors.New("valor do pagamento deve ser maior que zero")
	}

	if !dataValida(req.DataPagamento) {
		return 0, errors.New("data de pagamento inválida")
	}

	req.FormaPagamento = strings.TrimSpace(req.FormaPagamento)

	if !formaPagamentoValida(req.FormaPagamento) {
		return 0, errors.New("forma de pagamento inválida")
	}

	if _, _, err := s.Repo.BuscarParcela(ctx, parcelaID); err != nil {
		return 0, errors.New("parcela não encontrada")
	}

	return s.Repo.CriarPagamento(ctx, parcelaID, req)
}

func (s *Service) ListarPagamentos(
	ctx context.Context,
	parcelaID uint64,
) ([]Pagamento, error) {
	if parcelaID == 0 {
		return nil, errors.New("parcela inválida")
	}

	if _, _, err := s.Repo.BuscarParcela(ctx, parcelaID); err != nil {
		return nil, errors.New("parcela não encontrada")
	}

	return s.Repo.ListarPagamentos(ctx, parcelaID)
}

// =====================================================
// RESUMO FINANCEIRO
// =====================================================

func (s *Service) BuscarResumo(
	ctx context.Context,
	projetoID uint64,
) (*ResumoFinanceiro, error) {
	if projetoID > 0 {
		// Confirma que o projeto existe.
		var existe bool

		err := s.Repo.DB.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM projetos WHERE id = ?
			)
		`, projetoID).Scan(&existe)

		if err != nil {
			return nil, err
		}

		if !existe {
			return nil, errors.New("projeto não encontrado")
		}
	}

	return s.Repo.BuscarResumo(ctx, projetoID)
}

// =====================================================
// MOVIMENTAÇÕES
// =====================================================

func (s *Service) ListarMovimentacoes(
	ctx context.Context,
	filtro FiltroMovimentacoes,
) ([]Movimentacao, error) {
	if filtro.Tipo != "" &&
		filtro.Tipo != "entrada" &&
		filtro.Tipo != "saida" {
		return nil, errors.New("tipo deve ser entrada ou saida")
	}

	if filtro.ProjetoID > 0 {
		var existe bool

		err := s.Repo.DB.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM projetos WHERE id = ?
			)
		`, filtro.ProjetoID).Scan(&existe)

		if err != nil {
			return nil, err
		}

		if !existe {
			return nil, errors.New("projeto não encontrado")
		}
	}

	return s.Repo.ListarMovimentacoes(ctx, filtro)
}


// =====================================================
// RESUMO FINANCEIRO POR PROCESSO
// =====================================================

func (s *Service) BuscarResumoProcesso(
	ctx context.Context,
	processoID uint64,
) (*ResumoFinanceiroProcesso, error) {

	if processoID == 0 {
		return nil, errors.New("processo_id inválido")
	}

	var existe bool

	err := s.Repo.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM processos
			WHERE id = ?
		)
	`, processoID).Scan(&existe)

	if err != nil {
		return nil, err
	}

	if !existe {
		return nil, errors.New("processo não encontrado")
	}

	return s.Repo.BuscarResumoProcesso(ctx, processoID)
}

// =====================================================
// RESUMO FINANCEIRO POR TAREFA
// =====================================================

func (s *Service) BuscarResumoFinanceiroTarefa(
	ctx context.Context,
	tarefaID uint64,
) (*ResumoFinanceiroTarefa, error) {
	if tarefaID == 0 {
		return nil, errors.New("tarefa_id inválido")
	}

	return s.Repo.BuscarResumoFinanceiroTarefa(ctx, tarefaID)
}