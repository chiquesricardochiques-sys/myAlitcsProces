package fixedpayables

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNaoEncontrado: o registro pedido não existe.
var ErrNaoEncontrado = errors.New("pagamento fixo não encontrado")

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
func normalizar(in *PagamentoFixoInput) error {
	in.Descricao = strings.TrimSpace(in.Descricao)
	if in.Descricao == "" {
		return invalido("o campo descricao é obrigatório")
	}
	if muitoLongo(in.Descricao, 200) {
		return invalido("o campo descricao pode ter no máximo 200 caracteres")
	}
	in.Beneficiario = strings.TrimSpace(in.Beneficiario)
	if in.Beneficiario == "" {
		return invalido("o campo beneficiario é obrigatório")
	}
	if muitoLongo(in.Beneficiario, 150) {
		return invalido("o campo beneficiario pode ter no máximo 150 caracteres")
	}
	in.Valor = round2(in.Valor)
	if in.Valor <= 0 {
		return invalido("o campo valor deve ser maior que zero")
	}
	if in.Valor > valorMaximo {
		return invalido("o campo valor é grande demais")
	}
	in.Periodicidade = strings.ToLower(strings.TrimSpace(in.Periodicidade))
	if in.Periodicidade == "" {
		in.Periodicidade = "mensal"
	}
	switch in.Periodicidade {
	case "mensal", "bimestral", "trimestral", "semestral", "anual":
	default:
		return invalido("periodicidade inválido (use: mensal, bimestral, trimestral, semestral, anual)")
	}
	if in.DiaVencimento == 0 {
		in.DiaVencimento = 1
	}
	if in.DiaVencimento < 1 || in.DiaVencimento > 31 {
		return invalido("o campo dia_vencimento deve estar entre 1 e 31")
	}
	in.DataInicio = limparData(in.DataInicio)
	if in.DataInicio != nil && !dataValida(*in.DataInicio) {
		return invalido("o campo data_inicio é inválido (use AAAA-MM-DD)")
	}
	in.DataFim = limparData(in.DataFim)
	if in.DataFim != nil && !dataValida(*in.DataFim) {
		return invalido("o campo data_fim é inválido (use AAAA-MM-DD)")
	}
	in.FormaPagamento = strings.ToLower(strings.TrimSpace(in.FormaPagamento))
	if muitoLongo(in.FormaPagamento, 50) {
		return invalido("o campo forma_pagamento pode ter no máximo 50 caracteres")
	}
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = "ativo"
	}
	switch in.Status {
	case "ativo", "pausado", "encerrado":
	default:
		return invalido("status inválido (use: ativo, pausado, encerrado)")
	}
	in.Observacoes = strings.TrimSpace(in.Observacoes)
	if in.DataInicio != nil && in.DataFim != nil && *in.DataFim < *in.DataInicio {
		return invalido("data_fim não pode ser anterior a data_inicio")
	}
	return nil
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Insert(ctx context.Context, in PagamentoFixoInput) (*PagamentoFixo, error) {
	if err := normalizar(&in); err != nil {
		return nil, err
	}
	id, err := s.repo.Insert(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in PagamentoFixoInput) (*PagamentoFixo, error) {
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

func (s *Service) ListAll(ctx context.Context, filtros map[string]string) ([]PagamentoFixo, error) {
	limpos := map[string]string{}
	for k, v := range filtros {
		limpos[k] = strings.ToLower(strings.TrimSpace(v))
	}
	return s.repo.ListAll(ctx, limpos)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*PagamentoFixo, error) {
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
