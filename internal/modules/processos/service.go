
package processos

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrNomeObrigatorio      = errors.New("o campo nome é obrigatório")
	ErrNomeMuitoLongo       = errors.New("o nome pode ter no máximo 150 caracteres")
	ErrProjetoObrigatorio   = errors.New("o campo projeto_id é obrigatório")
	ErrClassificacaoLonga   = errors.New("a classificação pode ter no máximo 50 caracteres")
	ErrStatusInvalido      = errors.New("status inválido (use: ativo, pausado, concluido ou arquivado)")
	ErrProjetoNaoEncontrado = errors.New("projeto não encontrado")
	ErrNaoEncontrado       = errors.New("processo não encontrado")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// normalize padroniza os dados recebidos.
func (s *Service) normalize(in *ProcessoInput) error {
	in.Nome = strings.TrimSpace(in.Nome)
	in.Descricao = strings.TrimSpace(in.Descricao)
	in.Classificacao = strings.ToLower(strings.TrimSpace(in.Classificacao))
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))

	if in.Nome == "" {
		return ErrNomeObrigatorio
	}

	if utf8.RuneCountInString(in.Nome) > 150 {
		return ErrNomeMuitoLongo
	}

	if in.Classificacao == "" {
		in.Classificacao = ClassificacaoPadrao
	}

	if utf8.RuneCountInString(in.Classificacao) > 50 {
		return ErrClassificacaoLonga
	}

	if in.Status == "" {
		in.Status = StatusAtivo
	}

	if !statusValidos[in.Status] {
		return ErrStatusInvalido
	}

	return nil
}

// Insert cria um processo.
func (s *Service) Insert(ctx context.Context, in ProcessoInput) (*Processo, error) {
	if in.ProjetoID <= 0 {
		return nil, ErrProjetoObrigatorio
	}

	if err := s.normalize(&in); err != nil {
		return nil, err
	}

	existe, err := s.repo.ProjetoExiste(ctx, in.ProjetoID)
	if err != nil {
		return nil, err
	}

	if !existe {
		return nil, ErrProjetoNaoEncontrado
	}

	id, err := s.repo.Insert(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

// Update atualiza um processo existente.
func (s *Service) Update(ctx context.Context, id int64, in ProcessoInput) (*Processo, error) {
	if err := s.normalize(&in); err != nil {
		return nil, err
	}

	encontrado, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, err
	}

	if !encontrado {
		return nil, ErrNaoEncontrado
	}

	return s.repo.GetByID(ctx, id)
}

// ListAll lista processos e permite filtro por projeto.
func (s *Service) ListAll(ctx context.Context, projetoID int64) ([]Processo, error) {
	return s.repo.ListAll(ctx, projetoID)
}

// GetByID retorna um processo.
func (s *Service) GetByID(ctx context.Context, id int64) (*Processo, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, ErrNaoEncontrado
	}

	return p, nil
}
