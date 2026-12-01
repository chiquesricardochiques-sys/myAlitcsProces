package accountsreceivable

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNaoEncontrado: o registro pedido não existe.
var ErrNaoEncontrado = errors.New("conta a receber não encontrada")

// ValidacaoError: dado inválido enviado pelo cliente (vira HTTP 400).
type ValidacaoError struct {
	Msg string
}

func (e *ValidacaoError) Error() string { return e.Msg }

func invalido(msg string) error { return &ValidacaoError{Msg: msg} }

// Maior valor que cabe em DECIMAL(12,2).
const valorMaximo = 9999999999.99

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func muitoLongo(s string, max int) bool { return utf8.RuneCountInString(s) > max }

func limparData(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}

func dataValida(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

// normalizar limpa os textos, aplica os valores padrão e valida os dados.
func normalizar(in *ContaReceberInput) error {
	in.Descricao = strings.TrimSpace(in.Descricao)
	if in.Descricao == "" {
		return invalido("o campo descricao é obrigatório")
	}
	if muitoLongo(in.Descricao, 200) {
		return invalido("o campo descricao pode ter no máximo 200 caracteres")
	}
	in.Origem = strings.TrimSpace(in.Origem)
	if muitoLongo(in.Origem, 150) {
		return invalido("o campo origem pode ter no máximo 150 caracteres")
	}
	in.Pagador = strings.TrimSpace(in.Pagador)
	if in.Pagador == "" {
		return invalido("o campo pagador é obrigatório")
	}
	if muitoLongo(in.Pagador, 150) {
		return invalido("o campo pagador pode ter no máximo 150 caracteres")
	}
	in.ValorTotal = round2(in.ValorTotal)
	if in.ValorTotal <= 0 {
		return invalido("o campo valor_total deve ser maior que zero")
	}
	if in.ValorTotal > valorMaximo {
		return invalido("o campo valor_total é grande demais")
	}
	in.ValorRecebido = round2(in.ValorRecebido)
	if in.ValorRecebido < 0 {
		return invalido("o campo valor_recebido não pode ser negativo")
	}
	if in.ValorRecebido > valorMaximo {
		return invalido("o campo valor_recebido é grande demais")
	}
	in.Vencimento = limparData(in.Vencimento)
	if in.Vencimento == nil {
		return invalido("o campo vencimento é obrigatório (AAAA-MM-DD)")
	}
	if in.Vencimento != nil && !dataValida(*in.Vencimento) {
		return invalido("o campo vencimento é inválido (use AAAA-MM-DD)")
	}
	in.FormaPagamento = strings.ToLower(strings.TrimSpace(in.FormaPagamento))
	if muitoLongo(in.FormaPagamento, 50) {
		return invalido("o campo forma_pagamento pode ter no máximo 50 caracteres")
	}
	if in.Parcelas == 0 {
		in.Parcelas = 1
	}
	if in.Parcelas < 1 || in.Parcelas > 360 {
		return invalido("o campo parcelas deve estar entre 1 e 360")
	}
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = "pendente"
	}
	switch in.Status {
	case "pendente", "parcial", "recebido", "cancelado":
	default:
		return invalido("status inválido (use: pendente, parcial, recebido, cancelado)")
	}
	in.Observacoes = strings.TrimSpace(in.Observacoes)
	if in.ValorRecebido > in.ValorTotal {
		return invalido("valor_recebido não pode ser maior que valor_total")
	}
	if in.Status != "cancelado" {
		switch {
		case in.ValorRecebido >= in.ValorTotal:
			in.Status = "recebido"
		case in.ValorRecebido > 0:
			in.Status = "parcial"
		default:
			in.Status = "pendente"
		}
	}
	return nil
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Insert(ctx context.Context, in ContaReceberInput) (*ContaReceber, error) {
	if err := normalizar(&in); err != nil {
		return nil, err
	}
	id, err := s.repo.Insert(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in ContaReceberInput) (*ContaReceber, error) {
	if err := normalizar(&in); err != nil {
		return nil, err
	}
	found, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrNaoEncontrado
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListAll(ctx context.Context, filtros map[string]string) ([]ContaReceber, error) {
	limpos := map[string]string{}
	for k, v := range filtros {
		limpos[k] = strings.ToLower(strings.TrimSpace(v))
	}
	return s.repo.ListAll(ctx, limpos)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*ContaReceber, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNaoEncontrado
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	ok, err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNaoEncontrado
	}
	return nil
}
