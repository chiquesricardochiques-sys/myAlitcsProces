package habitos

import (
	"math"
	"sort"
	"strings"

	"gestor-api/internal/horarios"
)

const (
	janela    = 90  // dias que entram no retrato
	minimo    = 3   // registros com e sem o fator, para poder comparar
	diferenca = .25 // menos que isso pode ser acaso
)

// Quanto cada dia vale: fazendo todos os dias previstos, a mudança chega a 95%
// no fim do prazo. Um dia ruim tira uma parte, não zera.
func passo(vezes int) float64 { return 1 - math.Pow(.05, 1/float64(max(vezes, 1))) }

func (h *Habito) cai(data string) bool {
	if len(h.Dias) == 0 {
		return true
	}
	t, _ := horarios.Parse(data)
	for _, d := range h.Dias {
		if d == horarios.NomesDias[t.Weekday()] {
			return true
		}
	}
	return false
}

// regs vem do mais novo para o mais velho.
func (h *Habito) calcular(regs []Registro, hoje string) {
	h.Registros, h.Curva = regs, []Ponto{}
	h.Analise = analisar(regs, hoje)
	dia := map[string]string{} // se aconteceu alguma vez no dia, conta como sim
	for _, r := range regs {
		if r.Aconteceu {
			dia[r.Data] = "sim"
		} else if dia[r.Data] == "" {
			dia[r.Data] = "nao"
		}
	}
	h.Hoje = dia[hoje]
	h.Fase = "entender"
	if h.Objetivo == "entender" {
		h.TemHoje = true
		return
	}
	h.Previsto = horarios.SomaDias(h.Inicio, h.PrazoDias)
	h.TemHoje = h.Inicio <= hoje && h.cai(hoje)
	quer := "sim"
	if h.Objetivo == "quebrar" {
		quer = "nao"
	}
	forca := func(f float64) float64 {
		if quer == "nao" {
			f = 1 - f // o hábito ruim começa forte e vai perdendo força
		}
		return f * 100
	}
	vezes := 0
	for i := 0; i < h.PrazoDias; i++ {
		if h.cai(horarios.SomaDias(h.Inicio, i)) {
			vezes++
		}
	}
	k, f, antes, semana := passo(vezes), 0.0, 0.0, horarios.SomaDias(hoje, -7)
	for d := h.Inicio; d <= hoje; d = horarios.SomaDias(d, 1) {
		switch e := dia[d]; {
		case e == quer:
			f += (1 - f) * k
			h.Seguidos++
		case e != "":
			f -= f * k
			h.Seguidos = 0
		case d < hoje && h.cai(d): // sem registro não muda a força, mas não conta como seguido
			h.Seguidos = 0
		}
		if d <= semana {
			antes = f
		}
		if dia[d] != "" {
			h.Curva = append(h.Curva, Ponto{Data: d, Forca: forca(f)})
		}
	}
	h.Forca = forca(f)
	h.Mudou = h.Forca - forca(antes)
	switch {
	case h.FormadoEm != "":
		h.Fase = "formado"
	case h.Inicio > hoje:
		h.Fase = "planejado"
	default:
		h.Fase = "andamento"
		a, _ := horarios.Parse(h.Inicio)
		b, _ := horarios.Parse(hoje)
		h.Dia = int(b.Sub(a).Hours()/24) + 1
	}
}

func analisar(regs []Registro, hoje string) Analise {
	a := Analise{}
	t, _ := horarios.Parse(hoje)
	seg := horarios.SomaDias(hoje, -(int(t.Weekday())+6)%7)
	sem := map[string]*Semana{}
	a.Semanas = make([]Semana, 8)
	for i := range a.Semanas {
		a.Semanas[i].Inicio = horarios.SomaDias(seg, 7*(i-7))
		sem[a.Semanas[i].Inicio] = &a.Semanas[i]
	}
	faixas, dias := [4]int{}, [7]int{}
	sent, ctx := map[string]int{}, map[string]int{}
	de, meio, antes := horarios.SomaDias(hoje, 1-janela), horarios.SomaDias(hoje, -13), horarios.SomaDias(hoje, -27)
	var usados []Registro
	comTempo := 0
	for _, r := range regs {
		if r.Data < de || r.Data > hoje {
			continue
		}
		usados = append(usados, r)
		if r.Data <= antes {
			a.Compara = true
		}
		d, _ := horarios.Parse(r.Data)
		s := sem[horarios.SomaDias(r.Data, -(int(d.Weekday())+6)%7)]
		if !r.Aconteceu {
			if s != nil {
				s.Nao++
			}
			continue
		}
		a.Vezes++
		dias[(int(d.Weekday())+6)%7]++
		if r.Data >= meio {
			a.Agora++
		} else if r.Data >= antes {
			a.Antes++
		}
		if s != nil {
			s.Vezes++
		}
		if r.HoraMin != nil {
			faixas[min(*r.HoraMin/360, 3)]++
		}
		if r.Minutos != nil {
			comTempo++
			a.Minutos += *r.Minutos
			if s != nil {
				s.Minutos += *r.Minutos
			}
		}
		for _, x := range r.Sentimentos {
			sent[x]++
		}
		for _, x := range r.Contextos {
			ctx[x]++
		}
	}
	a.Registros = len(usados)
	if comTempo > 0 {
		a.MinutosMedia = int(math.Round(float64(a.Minutos) / float64(comTempo)))
	}
	for i, n := range []string{"madrugada", "manhã", "tarde", "noite"} {
		a.Faixas = append(a.Faixas, Conta{n, faixas[i]})
	}
	for i := range dias {
		a.DiasSemana = append(a.DiasSemana, Conta{horarios.NomesDias[(i+1)%7], dias[i]})
	}
	a.Sentimentos, a.Contextos, a.Fatores = ordenar(sent), ordenar(ctx), comparar(usados)
	return a
}

func ordenar(m map[string]int) []Conta {
	out := []Conta{}
	for n, x := range m {
		out = append(out, Conta{n, x})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].Nome < out[j].Nome
	})
	return out
}

// Só compara quando há registros dos dois tipos: com e sem o fator, tendo
// acontecido ou não. Mostra que andam juntos, não que um causa o outro.
func comparar(l []Registro) []Fator {
	tudo, sim := len(l), 0
	por := map[string]*Fator{}
	for _, r := range l {
		if r.Aconteceu {
			sim++
		}
		vistos := map[string]bool{}
		for _, n := range append(append([]string{}, r.Sentimentos...), r.Contextos...) {
			k := strings.ToLower(n)
			if vistos[k] {
				continue
			}
			vistos[k] = true
			if por[k] == nil {
				por[k] = &Fator{Nome: n}
			}
			por[k].Com++
			if r.Aconteceu {
				por[k].ComN++
			}
		}
	}
	out := []Fator{}
	for _, f := range por {
		f.Sem, f.SemN = tudo-f.Com, sim-f.ComN
		if f.Com < minimo || f.Sem < minimo {
			continue
		}
		if d := f.dif(); d >= diferenca {
			f.Forca = "mais"
		} else if d <= -diferenca {
			f.Forca = "menos"
		} else {
			continue
		}
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := math.Abs(out[i].dif()), math.Abs(out[j].dif())
		if a != b {
			return a > b
		}
		return out[i].Nome < out[j].Nome
	})
	return out
}

func (f Fator) dif() float64 {
	return float64(f.ComN)/float64(f.Com) - float64(f.SemN)/float64(f.Sem)
}
