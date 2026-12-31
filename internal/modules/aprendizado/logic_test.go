package aprendizado

import "testing"

func exemplo() []Bloco {
	return []Bloco{
		{ID: 1, Nome: "Base", Topicos: []Topico{
			{ID: 1, Peso: 90, Concluido: true},
			{ID: 2, Peso: 80, Itens: []Item{{Ok: true}, {Ok: false}}},
			{ID: 3, Peso: 20},
		}},
		{ID: 2, Nome: "Treino", Repete: "semana", Topicos: []Topico{{ID: 4, Peso: 90}, {ID: 5, Peso: 90}}},
	}
}

func TestFaixa(t *testing.T) {
	casos := map[int]string{100: "essencial", 70: "essencial", 69: "util", 40: "util", 39: "depois", 0: "depois"}
	for p, w := range casos {
		if faixa(p) != w {
			t.Errorf("faixa(%d) = %s, esperado %s", p, faixa(p), w)
		}
	}
}

func TestProgressoEProximo(t *testing.T) {
	b := exemplo()
	codificar(b, "A")
	for bi := range b {
		for ti := range b[bi].Topicos {
			b[bi].Topicos[ti].Fracao = fracao(b[bi].Topicos[ti])
		}
	}
	// caminho = tópicos 1 (100) e 2 (50): o 3 é "para depois" e o bloco semanal fica de fora
	if got := progresso(b); got != 75 {
		t.Errorf("progresso = %d, esperado 75", got)
	}
	p := proximo(b)
	if p == nil || p.TopicoID != 2 || p.Codigo != "A2" {
		t.Errorf("próximo = %+v, esperado tópico 2 (A2)", p)
	}
}

func TestProximoRespeitaDependencia(t *testing.T) {
	dep := uint64(9)
	b := []Bloco{{Topicos: []Topico{
		{ID: 1, Peso: 80, DependeID: &dep},
		{ID: 2, Peso: 80},
	}}}
	if p := proximo(b); p == nil || p.TopicoID != 2 {
		t.Errorf("devia pular o tópico bloqueado, veio %+v", p)
	}
}

func TestNumeracaoPorNumeros(t *testing.T) {
	b := exemplo()
	codificar(b, "1")
	if b[0].Topicos[1].Codigo != "1.2" || b[1].Topicos[0].Codigo != "2.1" {
		t.Errorf("códigos errados: %s %s", b[0].Topicos[1].Codigo, b[1].Topicos[0].Codigo)
	}
}

func TestLetras(t *testing.T) {
	if letras(0) != "A" || letras(25) != "Z" || letras(26) != "AA" {
		t.Errorf("letras erradas: %s %s %s", letras(0), letras(25), letras(26))
	}
}

func TestSemanaComecaNaSegunda(t *testing.T) {
	// 2026-12-31 é quinta-feira; a semana começa em 2026-12-28
	if got := semanaDe("2026-12-31"); got != "2026-12-28" {
		t.Errorf("semana = %s", got)
	}
	if got := semanaDe("2026-12-27"); got != "2026-12-21" { // domingo
		t.Errorf("semana do domingo = %s", got)
	}
}

func TestZerarSemana(t *testing.T) {
	b := Bloco{Repete: "semana", Topicos: []Topico{
		{ID: 1, Concluido: true, itemSemana: "2026-12-21", Itens: []Item{{Ok: true}}},
		{ID: 2, Concluido: true, itemSemana: "2026-12-28", Itens: []Item{{Ok: true}}},
	}}
	zerarSemana(&b, "2026-12-28")
	if b.Topicos[0].Concluido || b.Topicos[0].Itens[0].Ok {
		t.Error("o tópico da semana passada devia voltar a zero")
	}
	if !b.Topicos[1].Concluido || !b.Topicos[1].Itens[0].Ok {
		t.Error("o tópico desta semana devia ficar como está")
	}
}

func TestVezDoBloco(t *testing.T) {
	tops := []Topico{{ID: 4}, {ID: 5}, {ID: 6}}
	if v := vezDoBloco(tops, 0, "", "2026-12-28"); v != 4 {
		t.Errorf("sem histórico começa no primeiro, veio %d", v)
	}
	if v := vezDoBloco(tops, 5, "2026-12-28", "2026-12-28"); v != 5 {
		t.Errorf("na mesma semana segue o mesmo, veio %d", v)
	}
	if v := vezDoBloco(tops, 5, "2026-12-21", "2026-12-28"); v != 6 {
		t.Errorf("semana nova passa para o próximo, veio %d", v)
	}
	if v := vezDoBloco(tops, 6, "2026-12-21", "2026-12-28"); v != 4 {
		t.Errorf("depois do último volta ao primeiro, veio %d", v)
	}
}

func TestSequencia(t *testing.T) {
	d := map[string]bool{"2026-12-29": true, "2026-12-30": true, "2026-12-28": true}
	if n := sequencia(d, "2026-12-31"); n != 3 {
		t.Errorf("sequência (hoje sem estudo) = %d, esperado 3", n)
	}
	d["2026-12-31"] = true
	if n := sequencia(d, "2026-12-31"); n != 4 {
		t.Errorf("sequência = %d, esperado 4", n)
	}
	if n := sequencia(map[string]bool{"2026-12-20": true}, "2026-12-31"); n != 0 {
		t.Errorf("sequência quebrada = %d", n)
	}
}

func TestOcorrencias(t *testing.T) {
	semanal := gradeRow{DiaSemana: 1, APartir: "2026-12-29"} // segundas
	got := ocorrencias(semanal, "2026-12-28", "2027-01-11")
	if len(got) != 2 || got[0] != "2027-01-04" || got[1] != "2027-01-11" {
		t.Errorf("ocorrências semanais = %v", got)
	}
	fixa := gradeRow{Data: "2026-12-31"}
	if g := ocorrencias(fixa, "2026-12-28", "2027-01-03"); len(g) != 1 {
		t.Errorf("fixa dentro = %v", g)
	}
	if g := ocorrencias(fixa, "2027-01-01", "2027-01-03"); len(g) != 0 {
		t.Errorf("fixa fora = %v", g)
	}
}

func TestProximoEncontro(t *testing.T) {
	feito := "2026-12-20"
	l := []Encontro{
		{Tipo: "e", Data: "2026-12-20", FeitoEm: &feito},
		{Tipo: "r", Data: "2026-12-30"},
		{Tipo: "c", Data: "2027-01-09"},
	}
	e := proximoEncontro(l, "2026-12-31")
	if e == nil || e.Tipo != "r" || !e.Atrasado || e.Dias != -1 {
		t.Errorf("encontro = %+v", e)
	}
}
