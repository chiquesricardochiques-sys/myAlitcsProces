package painel

import "testing"

const hoje = "2026-12-31"

func TestClassificarRegistro(t *testing.T) {
	casos := []struct {
		nome                                    string
		status, padrao, dataRef, atualizado, es string
		qtd                                     int
		quer                                    string
	}{
		{"sugestão aguardando", "sugerido", "", "", "", "", 0, KAguardando},
		{"previsto aguardando", "previsto", "", "", "", "", 0, KAguardando},
		{"status atrasada", "atrasada", "a_fazer", "", "", "", 4, KAtrasado},
		{"aberta com prazo vencido", "a_fazer", "a_fazer", "2026-12-20", "", "", 4, KAtrasado},
		{"vence em 3 dias", "a_fazer", "a_fazer", "2027-01-03", "", "", 4, KVencendo},
		{"prazo longe", "a_fazer", "a_fazer", "2027-03-01", "2026-12-30", "", 4, ""},
		{"concluída com prazo velho não é atraso", "feita", "a_fazer", "2026-12-01", "", "", 4, ""},
		{"ideia solta há 10 dias", "solta", "solta", "", "2026-12-21", "", 3, KParado},
		{"ideia solta de ontem", "solta", "solta", "", "2026-12-30", "", 3, ""},
		{"registrada única não é parada", "registrada", "registrada", "", "2026-01-01", "", 1, ""},
		{"já evoluiu", "tratando", "solta", "", "2026-12-01", "", 3, ""},
	}
	for _, c := range casos {
		if got := ClassificarRegistro(c.status, c.padrao, c.qtd, c.dataRef, c.atualizado, hoje); got != c.quer {
			t.Errorf("%s: veio %q, esperado %q", c.nome, got, c.quer)
		}
	}
}

func TestSeveridades(t *testing.T) {
	if SeveridadeRegistros(KAtrasado, 0) != Critica || SeveridadeRegistros(KVencendo, 0) != Atencao {
		t.Error("atrasado é crítico e vencendo é atenção")
	}
	if SeveridadeRegistros(KAguardando, 1) != Info || SeveridadeRegistros(KAguardando, 5) != Atencao {
		t.Error("aguardando sobe de nível com a idade")
	}
	if s, ok := SeveridadeEncontro(-1); !ok || s != Critica {
		t.Error("encontro atrasado é crítico")
	}
	if s, ok := SeveridadeEncontro(0); !ok || s != Atencao {
		t.Error("encontro de hoje é atenção")
	}
	if _, ok := SeveridadeEncontro(9); ok {
		t.Error("encontro distante não aparece")
	}
}

func TestEsfriando(t *testing.T) {
	if d, ok := Esfriando("2026-12-24", true, 40, hoje, 5); !ok || d != 7 {
		t.Errorf("esfriando = %d %v", d, ok)
	}
	if _, ok := Esfriando("2026-12-29", true, 40, hoje, 5); ok {
		t.Error("estudou há 2 dias: não está esfriando")
	}
	if _, ok := Esfriando("2026-12-01", false, 40, hoje, 5); ok {
		t.Error("sem estreia não conta")
	}
	if _, ok := Esfriando("2026-12-01", true, 100, hoje, 5); ok {
		t.Error("concluído não conta")
	}
}

func TestMetaSemana(t *testing.T) {
	// 31/12/2026 é quinta (dia 4): esperado = 600*4/7 = 342
	esp, atrasado := MetaSemana(600, 100, hoje)
	if esp != 342 || !atrasado {
		t.Errorf("meta = %d %v", esp, atrasado)
	}
	if _, a := MetaSemana(600, 300, hoje); a {
		t.Error("estudou mais da metade do esperado")
	}
	// segunda-feira não cobra
	if _, a := MetaSemana(600, 0, "2026-12-28"); a {
		t.Error("segunda não cobra")
	}
	if _, a := MetaSemana(0, 0, hoje); a {
		t.Error("sem meta não cobra")
	}
}

func TestOrdenar(t *testing.T) {
	l := []Indicador{
		{ID: "c", Severidade: Info, N: 9},
		{ID: "b", Severidade: Atencao, N: 1},
		{ID: "a", Severidade: Critica, N: 1},
		{ID: "d", Severidade: Atencao, N: 5},
	}
	Ordenar(l)
	ordem := l[0].ID + l[1].ID + l[2].ID + l[3].ID
	if ordem != "adbc" {
		t.Errorf("ordem = %s", ordem)
	}
}
