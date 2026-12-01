package projects

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrNomeObrigatorio = errors.New("o campo nome é obrigatório")
	ErrNaoEncontrado   = errors.New("projeto não encontrado")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) normalize(in *ProjectInput) error {
	in.Nome = strings.TrimSpace(in.Nome)
	in.Descricao = strings.TrimSpace(in.Descricao)
	in.Status = strings.TrimSpace(in.Status)

	if in.Nome == "" {
		return ErrNomeObrigatorio
	}
	if in.Status == "" {
		in.Status = "ativo"
	}
	return nil
}

func (s *Service) Insert(ctx context.Context, in ProjectInput) (*Project, error) {
	if err := s.normalize(&in); err != nil {
		return nil, err
	}
	id, err := s.repo.Insert(ctx, in)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in ProjectInput) (*Project, error) {
	if err := s.normalize(&in); err != nil {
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

func (s *Service) ListAll(ctx context.Context) ([]Project, error) {
	return s.repo.ListAll(ctx)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Project, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNaoEncontrado
	}
	return p, nil
}
