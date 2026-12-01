package dashboard

import (
	"context"
	"errors"
	"math"
	"time"
)

var ErrProjetoNaoEncontrado = errors.New("projeto não encontrado")

const (
	mesesPadrao    = 6
	mesesMaximo    = 24
	diasPadrao     = 30
	diasMaximo     = 365
	limiteVenc     = 20
	limiteMovim    = 10
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func arredondar(v float64) float64 {
	return math.Round(v*100) / 100
}

func (s *Service) validarProjeto(
	ctx context.Context,
	projetoID uint64,
) error {
	if projetoID == 0 {
		return nil
	}

	existe, err := s.Repo.ProjetoExiste(ctx, projetoID)
	if err != nil {
		return err
	}

	if !existe {
		return ErrProjetoNaoEncontrado
	}

	return nil
}

func normalizarFiltro(f FiltroDashboard) FiltroDashboard {
	if f.Meses < 1 {
		f.Meses = mesesPadrao
	}
	if f.Meses > mesesMaximo {
		f.Meses = mesesMaximo
	}

	if f.DiasVencimento < 1 {
		f.DiasVencimento = diasPadrao
	}
	if f.DiasVencimento > diasMaximo {
		f.DiasVencimento = diasMaximo
	}

	return f
}

// Calcula os campos derivados e arredonda tudo em 2 casas.
func completarResumo(r *Resumo) {
	r.TotalAReceber = math.Max(r.TotalReceber-r.TotalRecebido, 0)
	r.TotalAPagar = math.Max(r.TotalPagar-r.TotalPago, 0)

	r.SaldoCaixa = r.TotalEntradas - r.TotalSaidas
	r.SaldoPrevisto = r.TotalAReceber - r.TotalAPagar

	r.TotalReceber = arredondar(r.TotalReceber)
	r.TotalRecebido = arredondar(r.TotalRecebido)
	r.TotalAReceber = arredondar(r.TotalAReceber)
	r.TotalPagar = arredondar(r.TotalPagar)
	r.TotalPago = arredondar(r.TotalPago)
	r.TotalAPagar = arredondar(r.TotalAPagar)
	r.TotalEntradas = arredondar(r.TotalEntradas)
	r.TotalSaidas = arredondar(r.TotalSaidas)
	r.SaldoCaixa = arredondar(r.SaldoCaixa)
	r.SaldoPrevisto = arredondar(r.SaldoPrevisto)
	r.VencidoReceber = arredondar(r.VencidoReceber)
	r.VencidoPagar = arredondar(r.VencidoPagar)
	r.Vence7dReceber = arredondar(r.Vence7dReceber)
	r.Vence7dPagar = arredondar(r.Vence7dPagar)
}

// =====================================================
// DASHBOARD COMPLETO
// =====================================================

func (s *Service) Dashboard(
	ctx context.Context,
	filtro FiltroDashboard,
) (*Dashboard, error) {
	filtro = normalizarFiltro(filtro)

	if err := s.validarProjeto(ctx, filtro.ProjetoID); err != nil {
		return nil, err
	}

	resumo, err := s.Repo.BuscarResumo(ctx, filtro.ProjetoID)
	if err != nil {
		return nil, err
	}
	completarResumo(resumo)

	projetos, err := s.Repo.ListarProjetos(ctx, filtro.ProjetoID)
	if err != nil {
		return nil, err
	}

	for i := range projetos {
		p := &projetos[i]

		p.TotalAReceber = arredondar(math.Max(p.TotalReceber-p.TotalRecebido, 0))
		p.TotalAPagar = arredondar(math.Max(p.TotalPagar-p.TotalPago, 0))
		p.Saldo = arredondar(p.TotalRecebido - p.TotalPago)

		p.TotalReceber = arredondar(p.TotalReceber)
		p.TotalRecebido = arredondar(p.TotalRecebido)
		p.TotalPagar = arredondar(p.TotalPagar)
		p.TotalPago = arredondar(p.TotalPago)
	}

	fluxo, err := s.Repo.FluxoMensal(ctx, filtro.ProjetoID, filtro.Meses)
	if err != nil {
		return nil, err
	}

	for i := range fluxo {
		fluxo[i].Entradas = arredondar(fluxo[i].Entradas)
		fluxo[i].Saidas = arredondar(fluxo[i].Saidas)
		fluxo[i].Saldo = arredondar(fluxo[i].Saldo)
	}

	vencimentos, err := s.Repo.ListarVencimentos(
		ctx, filtro.ProjetoID, filtro.DiasVencimento, limiteVenc,
	)
	if err != nil {
		return nil, err
	}

	movimentacoes, err := s.Repo.UltimasMovimentacoes(
		ctx, filtro.ProjetoID, limiteMovim,
	)
	if err != nil {
		return nil, err
	}

	return &Dashboard{
		GeradoEm:             time.Now().Format(time.RFC3339),
		ProjetoID:            filtro.ProjetoID,
		Resumo:               *resumo,
		Projetos:             projetos,
		FluxoMensal:          fluxo,
		Vencimentos:          vencimentos,
		UltimasMovimentacoes: movimentacoes,
	}, nil
}

// =====================================================
// SÓ O RESUMO (leve)
// =====================================================

func (s *Service) Resumo(
	ctx context.Context,
	projetoID uint64,
) (*Resumo, error) {
	if err := s.validarProjeto(ctx, projetoID); err != nil {
		return nil, err
	}

	resumo, err := s.Repo.BuscarResumo(ctx, projetoID)
	if err != nil {
		return nil, err
	}

	completarResumo(resumo)

	return resumo, nil
}

// =====================================================
// SÓ OS VENCIMENTOS
// =====================================================

func (s *Service) Vencimentos(
	ctx context.Context,
	projetoID uint64,
	dias int,
) ([]Vencimento, error) {
	if err := s.validarProjeto(ctx, projetoID); err != nil {
		return nil, err
	}

	f := normalizarFiltro(FiltroDashboard{DiasVencimento: dias})

	lista, err := s.Repo.ListarVencimentos(ctx, projetoID, f.DiasVencimento, 100)
	if err != nil {
		return nil, err
	}

	for i := range lista {
		lista[i].ValorPendente = arredondar(lista[i].ValorPendente)
	}

	return lista, nil
}
