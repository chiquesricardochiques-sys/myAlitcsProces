package tarefas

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

func (s *Service) BuscarFinanceiro(ctx context.Context, tarefaID uint64) (*FinanceiroTarefa, error) {
	existe, err := s.Repo.TarefaExiste(ctx, tarefaID)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, errors.New("tarefa não encontrada")
	}

	return s.Repo.BuscarFinanceiro(ctx, tarefaID)
}

func (s *Service) AtualizarFinanceiro(
	ctx context.Context,
	tarefaID uint64,
	req AtualizarFinanceiroTarefaRequest,
) error {
	if req.ValorPlanejado < 0 {
		return errors.New("valor planejado não pode ser negativo")
	}

	existe, err := s.Repo.TarefaExiste(ctx, tarefaID)
	if err != nil {
		return err
	}
	if !existe {
		return errors.New("tarefa não encontrada")
	}

	if err := s.Repo.GarantirFinanceiro(ctx, tarefaID); err != nil {
		return err
	}

	return s.Repo.AtualizarFinanceiro(ctx, tarefaID, req)
}

func (s *Service) CriarConta(
	ctx context.Context,
	tarefaID uint64,
	req CriarContaTarefaRequest,
) (uint64, error) {
	if strings.TrimSpace(req.Nome) == "" {
		return 0, errors.New("nome da conta é obrigatório")
	}

	if req.Tipo != "pagar" && req.Tipo != "receber" {
		return 0, errors.New("tipo deve ser pagar ou receber")
	}

	if req.ValorTotal <= 0 {
		return 0, errors.New("valor total deve ser maior que zero")
	}

	if req.QuantidadeParcelas < 1 {
		return 0, errors.New("quantidade de parcelas deve ser pelo menos 1")
	}

	if req.DataEmissao != nil && *req.DataEmissao != "" {
		if _, err := time.Parse("2006-01-02", *req.DataEmissao); err != nil {
			return 0, errors.New("data de emissão inválida")
		}
	}

	if req.DataVencimento != nil && *req.DataVencimento != "" {
		if _, err := time.Parse("2006-01-02", *req.DataVencimento); err != nil {
			return 0, errors.New("data de vencimento inválida")
		}
	}

	existe, err := s.Repo.TarefaExiste(ctx, tarefaID)
	if err != nil {
		return 0, err
	}
	if !existe {
		return 0, errors.New("tarefa não encontrada")
	}

	if err := s.Repo.GarantirFinanceiro(ctx, tarefaID); err != nil {
		return 0, err
	}

	return s.Repo.CriarConta(ctx, tarefaID, req)
}

func (s *Service) BuscarConta(ctx context.Context, contaID uint64) (*ContaFinanceiraTarefa, error) {
	return s.Repo.BuscarConta(ctx, contaID)
}

func (s *Service) ListarContas(ctx context.Context, tarefaID uint64) ([]ContaFinanceiraTarefa, error) {
	existe, err := s.Repo.TarefaExiste(ctx, tarefaID)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, errors.New("tarefa não encontrada")
	}

	return s.Repo.ListarContas(ctx, tarefaID)
}

func (s *Service) ExcluirConta(ctx context.Context, contaID uint64) error {
	return s.Repo.ExcluirConta(ctx, contaID)
}

func (s *Service) CriarParcela(
	ctx context.Context,
	contaID uint64,
	req CriarParcelaTarefaRequest,
) (uint64, error) {
	if req.NumeroParcela < 1 {
		return 0, errors.New("número da parcela inválido")
	}

	if req.Valor <= 0 {
		return 0, errors.New("valor da parcela deve ser maior que zero")
	}

	if _, err := time.Parse("2006-01-02", req.DataVencimento); err != nil {
		return 0, errors.New("data de vencimento inválida; use AAAA-MM-DD")
	}

	if _, err := s.Repo.BuscarConta(ctx, contaID); err != nil {
		return 0, errors.New("conta não encontrada")
	}

	return s.Repo.CriarParcela(ctx, contaID, req)
}

func (s *Service) ListarParcelas(ctx context.Context, contaID uint64) ([]ParcelaFinanceiraTarefa, error) {
	if _, err := s.Repo.BuscarConta(ctx, contaID); err != nil {
		return nil, errors.New("conta não encontrada")
	}

	return s.Repo.ListarParcelas(ctx, contaID)
}

func (s *Service) RegistrarPagamento(
	ctx context.Context,
	parcelaID uint64,
	req RegistrarPagamentoTarefaRequest,
) (uint64, error) {
	if req.Valor <= 0 {
		return 0, errors.New("valor do pagamento deve ser maior que zero")
	}

	if _, err := time.Parse("2006-01-02", req.DataPagamento); err != nil {
		return 0, errors.New("data de pagamento inválida; use AAAA-MM-DD")
	}

	if _, err := s.Repo.BuscarParcela(ctx, parcelaID); err != nil {
		return 0, errors.New("parcela não encontrada")
	}

	return s.Repo.CriarPagamento(ctx, parcelaID, req)
}

func (s *Service) ListarPagamentos(ctx context.Context, parcelaID uint64) ([]PagamentoFinanceiroTarefa, error) {
	if _, err := s.Repo.BuscarParcela(ctx, parcelaID); err != nil {
		return nil, errors.New("parcela não encontrada")
	}

	return s.Repo.ListarPagamentos(ctx, parcelaID)
}


func (s *Service) ListTarefas(
	ctx context.Context,
	processoID uint64,
) ([]TarefaListItem, error) {

	if processoID == 0 {
		return nil, errors.New("processo inválido")
	}

	return s.Repo.ListTarefas(ctx, processoID)
}