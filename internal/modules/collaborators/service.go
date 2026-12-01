package collaborators

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNaoEncontrado: o registro pedido não existe.
var ErrNaoEncontrado = errors.New("colaborador não encontrado")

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
func normalizar(in *ColaboradorInput) error {
	in.Nome = strings.TrimSpace(in.Nome)
	if in.Nome == "" {
		return invalido("o campo nome é obrigatório")
	}
	if muitoLongo(in.Nome, 150) {
		return invalido("o campo nome pode ter no máximo 150 caracteres")
	}
	in.Email = strings.TrimSpace(in.Email)
	if muitoLongo(in.Email, 150) {
		return invalido("o campo email pode ter no máximo 150 caracteres")
	}
	in.Telefone = strings.TrimSpace(in.Telefone)
	if muitoLongo(in.Telefone, 30) {
		return invalido("o campo telefone pode ter no máximo 30 caracteres")
	}
	in.Funcao = strings.TrimSpace(in.Funcao)
	if muitoLongo(in.Funcao, 100) {
		return invalido("o campo funcao pode ter no máximo 100 caracteres")
	}
	in.Tipo = strings.ToLower(strings.TrimSpace(in.Tipo))
	if in.Tipo == "" {
		in.Tipo = "dia_a_dia"
	}
	if muitoLongo(in.Tipo, 50) {
		return invalido("o campo tipo pode ter no máximo 50 caracteres")
	}
	in.Observacoes = strings.TrimSpace(in.Observacoes)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = "ativo"
	}
	switch in.Status {
	case "ativo", "inativo":
	default:
		return invalido("status inválido (use: ativo, inativo)")
	}
	return nil
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Insert(ctx context.Context, in ColaboradorInput) (*Colaborador, error) {
	if err := normalizar(&in); err != nil {
		return nil, err
	}
	id, err := s.repo.Insert(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in ColaboradorInput) (*Colaborador, error) {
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

func (s *Service) ListAll(ctx context.Context, filtros map[string]string) ([]Colaborador, error) {
	limpos := map[string]string{}
	for k, v := range filtros {
		limpos[k] = strings.ToLower(strings.TrimSpace(v))
	}
	return s.repo.ListAll(ctx, limpos)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Colaborador, error) {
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
