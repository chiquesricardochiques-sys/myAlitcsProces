package weeklyschedule

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
)

var ErrDataInvalida = errors.New("data inválida (use AAAA-MM-DD ou o número do dia, de 1 a 7)")

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// agrupar distribui os itens nos sete dias. O resultado sempre tem 7 posições
// (índice 0 = segunda ... 6 = domingo), mesmo para dias sem nada programado.
func agrupar(itens []Item) []Dia {
	dias := make([]Dia, 7)
	for i := range dias {
		dias[i] = Dia{
			DiaSemana: i + 1,
			DiaNome:   nomesDia[i+1],
			Itens:     []Item{},
		}
	}

	for _, it := range itens {
		if it.DiaSemana < 1 || it.DiaSemana > 7 {
			continue
		}
		d := &dias[it.DiaSemana-1]
		d.Itens = append(d.Itens, it)
		d.Quantidade++
		d.TotalMinutos += it.DuracaoMinutos
	}
	return dias
}

// resolverDia aceita uma data (AAAA-MM-DD) ou o número do dia (1 a 7).
// Como a programação é recorrente por dia da semana, a data só serve
// para descobrir qual dia da semana ela é.
func resolverDia(param string) (dia int, data string, err error) {
	param = strings.TrimSpace(param)

	if len(param) == 1 && param[0] >= '1' && param[0] <= '7' {
		return int(param[0] - '0'), "", nil
	}

	t, err := time.Parse("2006-01-02", param)
	if err != nil {
		return 0, "", ErrDataInvalida
	}

	dia = int(t.Weekday()) // Go: domingo = 0
	if dia == 0 {
		dia = 7
	}
	return dia, t.Format("2006-01-02"), nil
}

// Semana: visualização semanal (os sete dias com seus processos).
func (s *Service) Semana(ctx context.Context, projetoID int64) (*Semana, error) {
	itens, err := s.repo.Listar(ctx, projetoID, 0)
	if err != nil {
		return nil, err
	}
	return &Semana{Dias: agrupar(itens)}, nil
}

// Dia: visualização por dia, organizada por horário.
func (s *Service) Dia(ctx context.Context, param string, projetoID int64) (*Dia, error) {
	dia, data, err := resolverDia(param)
	if err != nil {
		return nil, err
	}

	itens, err := s.repo.Listar(ctx, projetoID, dia)
	if err != nil {
		return nil, err
	}

	d := agrupar(itens)[dia-1]
	d.Data = data
	return &d, nil
}

// Resumo: quantidade, tempo total e distribuição por dia.
func (s *Service) Resumo(ctx context.Context, projetoID int64) (*Resumo, error) {
	itens, err := s.repo.Listar(ctx, projetoID, 0)
	if err != nil {
		return nil, err
	}

	r := &Resumo{Distribuicao: make([]DistribuicaoDia, 0, 7)}
	distintos := map[int64]bool{}

	for _, it := range itens {
		distintos[it.ProcessoID] = true
		r.TotalMinutos += it.DuracaoMinutos
	}
	r.TotalBlocos = len(itens)
	r.TotalProcessos = len(distintos)

	for _, d := range agrupar(itens) {
		pct := 0.0
		if r.TotalMinutos > 0 {
			pct = math.Round(float64(d.TotalMinutos)/float64(r.TotalMinutos)*1000) / 10
		}
		r.Distribuicao = append(r.Distribuicao, DistribuicaoDia{
			DiaSemana:    d.DiaSemana,
			DiaNome:      d.DiaNome,
			Quantidade:   d.Quantidade,
			TotalMinutos: d.TotalMinutos,
			Percentual:   pct,
		})
	}
	return r, nil
}