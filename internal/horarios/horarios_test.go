package horarios

import "testing"

func TestSobrepoe(t *testing.T) {
	if !Sobrepoe(600, 60, 630, 60) {
		t.Error("10:00-11:00 e 10:30-11:30 se encostam")
	}
	if Sobrepoe(600, 60, 660, 30) {
		t.Error("terminar às 11:00 e começar às 11:00 não é choque")
	}
	if !Sobrepoe(600, 120, 630, 10) {
		t.Error("um dentro do outro é choque")
	}
}

func TestExpandir(t *testing.T) {
	// 2026-12-31 é quinta (4)
	semanal := Regra{DiaSemana: 4, APartir: "2026-12-31"}
	got := Expandir(semanal, "2026-12-28", "2027-01-14")
	if len(got) != 3 || got[0] != "2026-12-31" || got[2] != "2027-01-14" {
		t.Errorf("semanal = %v", got)
	}
	if g := Expandir(Regra{DiaSemana: 4, APartir: "2026-12-31", Ate: "2027-01-07"}, "2026-12-28", "2027-02-01"); len(g) != 2 {
		t.Errorf("com fim = %v", g)
	}
	if g := Expandir(Regra{DiaSemana: -1, Data: "2027-01-02"}, "2026-12-28", "2027-01-03"); len(g) != 1 {
		t.Errorf("pontual = %v", g)
	}
	if g := Expandir(Regra{DiaSemana: -1, Data: "2027-02-02"}, "2026-12-28", "2027-01-03"); len(g) != 0 {
		t.Errorf("pontual fora = %v", g)
	}
}

func TestConflitos(t *testing.T) {
	itens := []Item{
		{Origem: OrigemAgenda, ID: 1, Titulo: "Dentista", Data: "2026-12-31", InicioMin: 14 * 60, DuracaoMin: 60, Obrigatorio: true},
		{Origem: OrigemEstudo, ID: 7, Titulo: "Go", Data: "2026-12-31", InicioMin: 19 * 60, DuracaoMin: 40},
		{Origem: OrigemAgenda, ID: 2, Titulo: "Cancelado", Data: "2026-12-31", InicioMin: 14 * 60, DuracaoMin: 60, Estado: "pulado"},
		{Origem: OrigemProjetos, ID: 9, Titulo: "Tarefa sem hora", Data: "2026-12-31", InicioMin: -1},
	}
	c := Candidato{Data: "2026-12-31", InicioMin: 14*60 + 30, DuracaoMin: 30}
	got := Conflitos(itens, c)
	if len(got) != 1 || got[0].ID != 1 {
		t.Errorf("conflitos = %+v", got)
	}
	// ao editar o próprio item, ele não conta
	c.IgnorarOrigem, c.IgnorarID = OrigemAgenda, 1
	if got := Conflitos(itens, c); len(got) != 0 {
		t.Errorf("deveria ignorar o próprio: %+v", got)
	}
	// repete toda semana: acha o choque de 4 semanas à frente
	itens = append(itens, Item{Origem: OrigemEstudo, ID: 8, Titulo: "Inglês", Data: "2027-01-14", InicioMin: 20 * 60, DuracaoMin: 30})
	rep := Candidato{Data: "2026-12-31", Repete: true, InicioMin: 20*60 + 10, DuracaoMin: 20}
	if got := Conflitos(itens, rep); len(got) != 1 || got[0].ID != 8 {
		t.Errorf("repetição = %+v", got)
	}
	// dia diferente não bate
	if got := Conflitos(itens, Candidato{Data: "2027-01-02", InicioMin: 14 * 60, DuracaoMin: 60}); len(got) != 0 {
		t.Errorf("outro dia = %+v", got)
	}
}

func TestMarcarConflitos(t *testing.T) {
	itens := []Item{
		{Origem: OrigemAgenda, ID: 1, Data: "2026-12-31", InicioMin: 600, DuracaoMin: 60},
		{Origem: OrigemEstudo, ID: 2, Data: "2026-12-31", InicioMin: 630, DuracaoMin: 30},
		{Origem: OrigemAgenda, ID: 3, Data: "2026-12-31", InicioMin: 900, DuracaoMin: 30},
		{Origem: OrigemAgenda, ID: 4, Data: "2026-12-31", InicioMin: 600, DuracaoMin: 60, Estado: "pulado"},
	}
	if n := MarcarConflitos(itens); n != 2 {
		t.Errorf("marcados = %d", n)
	}
	if !itens[0].Conflito || !itens[1].Conflito || itens[2].Conflito || itens[3].Conflito {
		t.Errorf("marcas erradas: %+v", itens)
	}
}

func TestHora(t *testing.T) {
	if Hora(14*60+5) != "14:05" || Hora(0) != "00:00" {
		t.Error("formato de hora")
	}
}

func TestRotinas(t *testing.T) {
	igual := func(nome string, got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %v, queria %v", nome, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s = %v, queria %v", nome, got, want)
			}
		}
	}
	// academia: terça, quinta e sexta (2027-01-05 é terça)
	academia := Regra{DiaSemana: -1, Repete: "semana", Dias: [7]bool{2: true, 4: true, 5: true}, APartir: "2027-01-05"}
	igual("academia", Expandir(academia, "2027-01-04", "2027-01-12"), "2027-01-05", "2027-01-07", "2027-01-08", "2027-01-12")
	// assinatura: dia 31 cai no último dia dos meses curtos
	igual("mes", Expandir(Regra{DiaSemana: -1, Repete: "mes", DiaMes: 31, APartir: "2027-01-01"}, "2027-01-01", "2027-04-30"),
		"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30")
	// conceito 3 vezes: pular um dia não gasta uma vez, e a conta vem do começo
	tres := Regra{DiaSemana: -1, Repete: "dia", Vezes: 3, APartir: "2027-01-05"}
	igual("tres", Expandir(tres, "2027-01-01", "2027-02-01"), "2027-01-05", "2027-01-06", "2027-01-07")
	tres.Pulados = map[string]bool{"2027-01-06": true}
	igual("tres com pulo", Expandir(tres, "2027-01-06", "2027-02-01"), "2027-01-06", "2027-01-07", "2027-01-08")
	if o := Ocorrencias(tres, "2027-01-08", "2027-02-01"); len(o) != 1 || o[0].Vez != 3 {
		t.Errorf("vez = %+v", o)
	}
	larga := Regra{DiaSemana: -1, Data: "2027-01-05", Ate: "2027-01-08"}
	igual("vários dias", Expandir(larga, "2027-01-06", "2027-02-01"), "2027-01-06", "2027-01-07", "2027-01-08")
	larga.FeitoEm = "2027-01-06"
	igual("feita antes do prazo", Expandir(larga, "2027-01-01", "2027-02-01"), "2027-01-05", "2027-01-06")
	igual("com fim", Expandir(Regra{DiaSemana: -1, Repete: "dia", APartir: "2027-01-05", Ate: "2027-01-06"}, "2027-01-01", "2027-02-01"), "2027-01-05", "2027-01-06")
}
