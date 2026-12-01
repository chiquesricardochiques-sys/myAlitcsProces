package dashboard

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	var (
		resumo       Resumo
		projetos     []ProjetoDashboard
		programacoes []ProgramacaoDashboard
	)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		var err error
		resumo, err = s.repository.GetResumo(gctx)
		if err != nil {
			return fmt.Errorf("erro ao buscar resumo: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		projetos, err = s.repository.GetProjetos(gctx)
		if err != nil {
			return fmt.Errorf("erro ao buscar projetos: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		programacoes, err = s.repository.GetSemana(gctx)
		if err != nil {
			return fmt.Errorf("erro ao buscar programacao semanal: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	semana := []DiaDashboard{
		{DiaSemana: 1, Nome: "Segunda-feira", Programacoes: []ProgramacaoDashboard{}},
		{DiaSemana: 2, Nome: "Terça-feira", Programacoes: []ProgramacaoDashboard{}},
		{DiaSemana: 3, Nome: "Quarta-feira", Programacoes: []ProgramacaoDashboard{}},
		{DiaSemana: 4, Nome: "Quinta-feira", Programacoes: []ProgramacaoDashboard{}},
		{DiaSemana: 5, Nome: "Sexta-feira", Programacoes: []ProgramacaoDashboard{}},
		{DiaSemana: 6, Nome: "Sábado", Programacoes: []ProgramacaoDashboard{}},
		{DiaSemana: 7, Nome: "Domingo", Programacoes: []ProgramacaoDashboard{}},
	}

	for _, programacao := range programacoes {
		indice := programacao.DiaSemana - 1

		if indice < 0 || indice >= len(semana) {
			continue
		}

		semana[indice].Programacoes = append(
			semana[indice].Programacoes,
			programacao,
		)
	}

	return &DashboardResponse{
		Resumo:   resumo,
		Projetos: projetos,
		Semana:   semana,
	}, nil
}