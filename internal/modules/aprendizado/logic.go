package aprendizado

import "time"

// Regras puras do aparelho de aprendizado (sem banco), fáceis de testar.

const layout = "2006-01-02"

const (
	PesoEssencial = 70
	PesoCorte     = 40 // abaixo disso o tópico vai para "para depois"
)

func faixa(peso int) string {
	switch {
	case peso >= PesoEssencial:
		return "essencial"
	case peso >= PesoCorte:
		return "util"
	default:
		return "depois"
	}
}

func parseData(s string) (time.Time, bool) {
	t, err := time.Parse(layout, s)
	return t, err == nil
}

func fmtData(t time.Time) string { return t.Format(layout) }

// Segunda-feira da semana de d.
func inicioSemana(d time.Time) time.Time {
	off := (int(d.Weekday()) + 6) % 7
	return time.Date(d.Year(), d.Month(), d.Day()-off, 0, 0, 0, 0, time.UTC)
}

func semanaDe(data string) string {
	d, ok := parseData(data)
	if !ok {
		return ""
	}
	return fmtData(inicioSemana(d))
}

func diasEntre(de, ate string) int {
	a, ok1 := parseData(de)
	b, ok2 := parseData(ate)
	if !ok1 || !ok2 {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

func somaDias(data string, n int) string {
	d, ok := parseData(data)
	if !ok {
		return data
	}
	return fmtData(d.AddDate(0, 0, n))
}

// Quanto do tópico já foi feito (0-100).
func fracao(t Topico) int {
	if t.Concluido {
		return 100
	}
	if len(t.Itens) == 0 {
		return 0
	}
	ok := 0
	for _, it := range t.Itens {
		if it.Ok {
			ok++
		}
	}
	return ok * 100 / len(t.Itens)
}

// Tópicos do caminho: blocos em sequência (não semanais) e peso >= corte.
func caminho(blocos []Bloco) []*Topico {
	var lista []*Topico
	for bi := range blocos {
		if blocos[bi].Repete != "" {
			continue
		}
		for ti := range blocos[bi].Topicos {
			if blocos[bi].Topicos[ti].Peso >= PesoCorte {
				lista = append(lista, &blocos[bi].Topicos[ti])
			}
		}
	}
	return lista
}

// Média do que foi feito no caminho (0-100).
func progresso(blocos []Bloco) int {
	c := caminho(blocos)
	if len(c) == 0 {
		return 0
	}
	soma := 0
	for _, t := range c {
		soma += t.Fracao
	}
	return soma / len(c)
}

// Primeiro tópico do caminho ainda não feito nem pulado, respeitando dependência.
func proximo(blocos []Bloco) *Proximo {
	feitos := map[uint64]bool{}
	for bi := range blocos {
		for _, t := range blocos[bi].Topicos {
			if t.Concluido {
				feitos[t.ID] = true
			}
		}
	}
	for bi := range blocos {
		b := blocos[bi]
		if b.Repete != "" {
			continue
		}
		for _, t := range b.Topicos {
			if t.Peso < PesoCorte || t.Concluido || t.Pulado {
				continue
			}
			if t.DependeID != nil && !feitos[*t.DependeID] {
				continue
			}
			return &Proximo{TopicoID: t.ID, Nome: t.Nome, BlocoNome: b.Nome, Codigo: t.Codigo}
		}
	}
	return nil
}

func letras(i int) string {
	s := ""
	i++
	for i > 0 {
		i--
		s = string(rune('A'+i%26)) + s
		i = i / 26
	}
	return s
}

// Códigos A1, A2, B1... ou 1.1, 1.2, 2.1...
func codificar(blocos []Bloco, numeracao string) {
	for bi := range blocos {
		prefixo, sep := letras(bi), ""
		if numeracao == "1" {
			prefixo, sep = itoa(bi+1), "."
		}
		blocos[bi].Codigo = prefixo
		for ti := range blocos[bi].Topicos {
			t := &blocos[bi].Topicos[ti]
			t.Codigo = prefixo + sep + itoa(ti+1)
			t.Faixa = faixa(t.Peso)
		}
	}
}

func itoa(n int) string { return uitoa(uint64(n)) }

// Em blocos semanais, os itens voltam a zero toda semana nova.
// Retorna true se algo foi zerado em memória.
func zerarSemana(b *Bloco, semana string) {
	if b.Repete == "" {
		return
	}
	for ti := range b.Topicos {
		t := &b.Topicos[ti]
		if t.itemSemana == semana {
			continue
		}
		t.Concluido = false
		for ii := range t.Itens {
			t.Itens[ii].Ok = false
		}
	}
}

// Qual tópico de um bloco semanal é o da vez.
func vezDoBloco(topicos []Topico, ultimo uint64, rodSemana, semana string) uint64 {
	if len(topicos) == 0 {
		return 0
	}
	pos := -1
	for i, t := range topicos {
		if t.ID == ultimo {
			pos = i
		}
	}
	if pos >= 0 && rodSemana == semana {
		return topicos[pos].ID
	}
	return topicos[(pos+1)%len(topicos)].ID
}

// Dias seguidos com estudo, terminando hoje (ou ontem, se hoje ainda não estudou).
func sequencia(dias map[string]bool, hoje string) int {
	d := hoje
	if !dias[d] {
		d = somaDias(hoje, -1)
	}
	n := 0
	for dias[d] {
		n++
		d = somaDias(d, -1)
	}
	return n
}

// Dias da semana (0=domingo) de uma data.
func diaSemana(data string) int {
	d, ok := parseData(data)
	if !ok {
		return 0
	}
	return int(d.Weekday())
}

// Ocorrências de um horário dentro de [de, ate].
func ocorrencias(g gradeRow, de, ate string) []string {
	var out []string
	if g.Data != "" {
		if g.Data >= de && g.Data <= ate {
			out = append(out, g.Data)
		}
		return out
	}
	d, ok := parseData(de)
	fim, ok2 := parseData(ate)
	if !ok || !ok2 {
		return nil
	}
	for !d.After(fim) {
		s := fmtData(d)
		if int(d.Weekday()) == g.DiaSemana && (g.APartir == "" || s >= g.APartir) {
			out = append(out, s)
		}
		d = d.AddDate(0, 0, 1)
	}
	return out
}

func nomeEncontro(tipo string) string {
	switch tipo {
	case "e":
		return "Estreia"
	case "r":
		return "Reencontro"
	default:
		return "Conquista"
	}
}

// O primeiro encontro ainda não feito.
func proximoEncontro(lista []Encontro, hoje string) *Encontro {
	for i := range lista {
		lista[i].Nome = nomeEncontro(lista[i].Tipo)
		lista[i].Dias = diasEntre(hoje, lista[i].Data)
		lista[i].Atrasado = lista[i].FeitoEm == nil && lista[i].Dias < 0
	}
	for i := range lista {
		if lista[i].FeitoEm == nil {
			e := lista[i]
			return &e
		}
	}
	return nil
}
