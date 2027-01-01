package agenda

import (
	"context"
	"sort"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

// Como foi o período: o que fiz, o que não fiz, o que ficou sem registro e por
// quê. Conta a agenda e a grade de estudo, até hoje. Hoje só entra se já foi marcado.
func (s *Service) Avaliar(ctx context.Context, de, ate string, plano uint64) (*Avaliacao, error) {
	a, ok1 := horarios.Parse(de)
	b, ok2 := horarios.Parse(ate)
	if !ok1 || !ok2 || b.Before(a) || b.Sub(a).Hours() > 24*731 {
		return nil, httpx.Invalido("período inválido (até 2 anos)")
	}
	itens, err := horarios.Carregar(ctx, s.db, de, ate)
	if err != nil {
		return nil, err
	}
	if plano > 0 {
		dele := itens[:0]
		for _, it := range itens {
			if it.PlanoID == plano {
				dele = append(dele, it)
			}
		}
		itens = dele
	}
	horarios.Ordenar(itens)
	return avaliar(itens, de, ate, s.hoje()), nil
}

func avaliar(itens []horarios.Item, de, ate, hoje string) *Avaliacao {
	r := &Avaliacao{De: de, Ate: ate, Motivos: map[string]int{}, Ocorrencias: []horarios.Item{}, Pendentes: []horarios.Item{}, Planos: []Fatia{}, Itens: []Fatia{}, Semanas: []Fatia{}}
	for _, n := range []int{1, 2, 3, 4, 5, 6, 0} {
		r.DiasSemana = append(r.DiasSemana, Fatia{Nome: horarios.NomesDias[n]})
	}
	// uma semana para cada coluna do gráfico, mesmo sem nada nela
	ini, _ := horarios.Parse(de)
	ini = ini.AddDate(0, 0, -(int(ini.Weekday())+6)%7)
	for d := horarios.Fmt(ini); d <= min(ate, hoje); d = horarios.SomaDias(d, 7) {
		r.Semanas = append(r.Semanas, Fatia{Nome: d})
	}
	planos, nomes := map[uint64]*Fatia{}, map[string]*Fatia{}
	for _, it := range itens {
		if it.Estado == "pulado" || it.Nota != "" {
			r.Ocorrencias = append(r.Ocorrencias, it)
		}
		if it.Estado == "pulado" {
			m := it.Motivo
			if m == "" {
				m = "nao_disse"
			}
			r.Motivos[m]++
		}
		if it.Data > hoje || (it.Data == hoje && it.Estado == "") {
			continue
		}
		if it.Ate != "" && it.Estado != "feito" && it.Data != it.Ate {
			continue // tarefa de vários dias: só conta quando termina ou quando o prazo acaba
		}
		p := Placar{Previstos: 1}
		switch it.Estado {
		case "feito":
			p.Feitos = 1
		case "pulado":
			p.NaoFeitos = 1
		default:
			p.SemRegistro = 1
			r.Pendentes = append(r.Pendentes, it)
		}
		d, _ := horarios.Parse(it.Data)
		dow := (int(d.Weekday()) + 6) % 7
		sem := int(d.Sub(ini).Hours()/24) / 7
		r.Placar.mais(p)
		r.DiasSemana[dow].mais(p)
		r.Semanas[sem].mais(p)
		if it.PlanoID > 0 {
			if planos[it.PlanoID] == nil {
				planos[it.PlanoID] = &Fatia{Nome: it.Plano, ID: it.PlanoID}
			}
			planos[it.PlanoID].mais(p)
		}
		k := it.Origem + "|" + it.Titulo
		if nomes[k] == nil {
			nomes[k] = &Fatia{Nome: it.Titulo}
		}
		nomes[k].mais(p)
	}
	for _, f := range planos {
		r.Planos = append(r.Planos, *f)
	}
	for _, f := range nomes {
		r.Itens = append(r.Itens, *f)
	}
	falta := func(l []Fatia) { // primeiro o que mais ficou para trás
		sort.Slice(l, func(i, j int) bool {
			a, b := l[i].Previstos-l[i].Feitos, l[j].Previstos-l[j].Feitos
			if a != b {
				return a > b
			}
			return l[i].Nome < l[j].Nome
		})
	}
	falta(r.Planos)
	falta(r.Itens)
	sort.SliceStable(r.Ocorrencias, func(i, j int) bool { return r.Ocorrencias[i].Data > r.Ocorrencias[j].Data })
	sort.SliceStable(r.Pendentes, func(i, j int) bool { return r.Pendentes[i].Data > r.Pendentes[j].Data })
	r.Pendentes = r.Pendentes[:min(len(r.Pendentes), 30)]
	if len(r.Ocorrencias) > 100 {
		r.Ocorrencias = r.Ocorrencias[:100]
	}
	return r
}

func (p *Placar) mais(q Placar) {
	p.Previstos += q.Previstos
	p.Feitos += q.Feitos
	p.NaoFeitos += q.NaoFeitos
	p.SemRegistro += q.SemRegistro
}
