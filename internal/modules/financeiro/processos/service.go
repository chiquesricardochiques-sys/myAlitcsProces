package processos

import (
	"errors"
)

type ProcessosFinanceiroService struct {
	Repo *ProcessosFinanceiroRepository
}

func NewProcessosFinanceiroService(repo *ProcessosFinanceiroRepository) *ProcessosFinanceiroService {
	return &ProcessosFinanceiroService{Repo: repo}
}

// =========================================================
// FINANCEIRO
// =========================================================

func (s *ProcessosFinanceiroService) BuscarFinanceiro(processoID int64) (*FinanceiroProcesso, error) {
	if processoID <= 0 {
		return nil, errors.New("processo inválido")
	}

	return s.Repo.BuscarFinanceiro(processoID)
}

func (s *ProcessosFinanceiroService) AtualizarFinanceiro(
	processoID int64,
	req AtualizarFinanceiroProcessoRequest,
) error {
	if processoID <= 0 {
		return errors.New("processo inválido")
	}

	if req.ValorPlanejado < 0 {
		return errors.New("valor planejado não pode ser negativo")
	}

	return s.Repo.AtualizarFinanceiro(processoID, req)
}

// =========================================================
// CONTAS
// =========================================================

func (s *ProcessosFinanceiroService) ListarContas(processoID int64) ([]ContaProcesso, error) {
	if processoID <= 0 {
		return nil, errors.New("processo inválido")
	}

	return s.Repo.ListarContas(processoID)
}

func (s *ProcessosFinanceiroService) CriarConta(
	processoID int64,
	req CriarContaProcessoRequest,
) (int64, error) {
	if processoID <= 0 {
		return 0, errors.New("processo inválido")
	}

	if req.Tipo != "pagar" && req.Tipo != "receber" {
		return 0, errors.New("tipo deve ser pagar ou receber")
	}

	if req.Descricao == "" {
		return 0, errors.New("descrição obrigatória")
	}

	if req.ValorTotal <= 0 {
		return 0, errors.New("valor total deve ser maior que zero")
	}

	if req.QuantidadeParcelas <= 0 {
		return 0, errors.New("quantidade de parcelas inválida")
	}

	if req.DataEmissao == "" {
		return 0, errors.New("data de emissão obrigatória")
	}

	return s.Repo.CriarConta(processoID, req)
}

func (s *ProcessosFinanceiroService) BuscarConta(id int64) (*ContaProcesso, error) {
	if id <= 0 {
		return nil, errors.New("conta inválida")
	}

	return s.Repo.BuscarConta(id)
}

func (s *ProcessosFinanceiroService) ExcluirConta(id int64) error {
	if id <= 0 {
		return errors.New("conta inválida")
	}

	return s.Repo.ExcluirConta(id)
}

// =========================================================
// PARCELAS
// =========================================================

func (s *ProcessosFinanceiroService) ListarParcelas(contaID int64) ([]ParcelaProcesso, error) {
	if contaID <= 0 {
		return nil, errors.New("conta inválida")
	}

	return s.Repo.ListarParcelas(contaID)
}

func (s *ProcessosFinanceiroService) CriarParcela(
	contaID int64,
	req CriarParcelaProcessoRequest,
) (int64, error) {
	if contaID <= 0 {
		return 0, errors.New("conta inválida")
	}

	if req.NumeroParcela <= 0 {
		return 0, errors.New("número da parcela inválido")
	}

	if req.ValorParcela <= 0 {
		return 0, errors.New("valor da parcela deve ser maior que zero")
	}

	if req.DataVencimento == "" {
		return 0, errors.New("data de vencimento obrigatória")
	}

	return s.Repo.CriarParcela(contaID, req)
}

// =========================================================
// PAGAMENTOS
// =========================================================

func (s *ProcessosFinanceiroService) CriarPagamento(
	parcelaID int64,
	req CriarPagamentoProcessoRequest,
) (int64, error) {
	if parcelaID <= 0 {
		return 0, errors.New("parcela inválida")
	}

	if req.Valor <= 0 {
		return 0, errors.New("valor do pagamento deve ser maior que zero")
	}

	if req.DataPagamento == "" {
		return 0, errors.New("data do pagamento obrigatória")
	}

	return s.Repo.CriarPagamento(parcelaID, req)
}