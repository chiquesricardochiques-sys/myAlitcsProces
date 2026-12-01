package subscriptions

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNaoEncontrado: o registro pedido não existe.
var ErrNaoEncontrado = errors.New("assinatura não encontrada")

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
func normalizar(in *AssinaturaInput) error {
	in.Nome = strings.TrimSpace(in.Nome)
	if in.Nome == "" {
		return invalido("o campo nome é obrigatório")
	}
	if muitoLongo(in.Nome, 150) {
		return invalido("o campo nome pode ter no máximo 150 caracteres")
	}
	in.Fornecedor = strings.TrimSpace(in.Fornecedor)
	if muitoLongo(in.Fornecedor, 150) {
		return invalido("o campo fornecedor pode ter no máximo 150 caracteres")
	}
	in.Categoria = strings.ToLower(strings.TrimSpace(in.Categoria))
	if in.Categoria == "" {
		in.Categoria = "geral"
	}
	if muitoLongo(in.Categoria, 100) {
		return invalido("o campo categoria pode ter no máximo 100 caracteres")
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
	case "mensal", "trimestral", "semestral", "anual":
	default:
		return invalido("periodicidade inválido (use: mensal, trimestral, semestral, anual)")
	}
	in.DataInicio = limparData(in.DataInicio)
	if in.DataInicio != nil && !dataValida(*in.DataInicio) {
		return invalido("o campo data_inicio é inválido (use AAAA-MM-DD)")
	}
	in.ProximaRenovacao = limparData(in.ProximaRenovacao)
	if in.ProximaRenovacao != nil && !dataValida(*in.ProximaRenovacao) {
		return invalido("o campo proxima_renovacao é inválido (use AAAA-MM-DD)")
	}
	if in.RenovacaoAutomatica == nil {
		v := true
		in.RenovacaoAutomatica = &v
	}
	in.DataCancelamento = limparData(in.DataCancelamento)
	if in.DataCancelamento != nil && !dataValida(*in.DataCancelamento) {
		return invalido("o campo data_cancelamento é inválido (use AAAA-MM-DD)")
	}
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = "ativa"
	}
	switch in.Status {
	case "ativa", "pausada", "cancelada":
	default:
		return invalido("status inválido (use: ativa, pausada, cancelada)")
	}
	in.Observacoes = strings.TrimSpace(in.Observacoes)
	if in.Status == "cancelada" && in.DataCancelamento == nil {
		hoje := time.Now().Format("2006-01-02")
		in.DataCancelamento = &hoje
	}
	return nil
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Insert(ctx context.Context, in AssinaturaInput) (*Assinatura, error) {
	if err := normalizar(&in); err != nil {
		return nil, err
	}
	id, err := s.repo.Insert(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in AssinaturaInput) (*Assinatura, error) {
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

func (s *Service) ListAll(ctx context.Context, filtros map[string]string) ([]Assinatura, error) {
	limpos := map[string]string{}
	for k, v := range filtros {
		limpos[k] = strings.ToLower(strings.TrimSpace(v))
	}
	return s.repo.ListAll(ctx, limpos)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Assinatura, error) {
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
