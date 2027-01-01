package habitos

import (
	"testing"

	"gestor-api/internal/horarios"
)

func reg(data string, sim bool, ctx ...string) Registro {
	return Registro{Data: data, Aconteceu: sim, Contextos: ctx}
}

func TestForca(t *testing.T) {
	faz := func(obj, hoje string, n int, sim bool, mais ...Registro) Habito {
		h := Habito{Entrada: Entrada{Objetivo: obj, Inicio: "2027-01-01", PrazoDias: 66}}
		var l []Registro
		for i := 0; i < n; i++ {
			l = append(l, reg(horarios.SomaDias("2027-01-01", i), sim))
		}
		h.calcular(append(l, mais...), hoje)
		return h
	}
	h := faz("criar", "2027-03-07", 66, true)
	if h.Forca < 94.9 || h.Forca > 95.1 || h.Seguidos != 66 || h.Dia != 66 || h.Previsto != "2027-03-08" || h.Fase != "andamento" {
		t.Errorf("criar: forca=%v seguidos=%d dia=%d previsto=%s fase=%s", h.Forca, h.Seguidos, h.Dia, h.Previsto, h.Fase)
	}
	if r := faz("criar", "2027-03-08", 66, true, reg("2027-03-08", false)); r.Forca >= h.Forca || r.Forca < 85 || r.Seguidos != 0 {
		t.Errorf("um dia ruim tira pouco: %v", r.Forca)
	}
	// o ruim começa em 100 e cai quando não acontece
	if h = faz("quebrar", "2027-03-07", 66, false); h.Forca < 4.9 || h.Forca > 5.1 || h.Mudou >= 0 {
		t.Errorf("quebrar: %v mudou=%v", h.Forca, h.Mudou)
	}
	if h = faz("quebrar", "2026-12-20", 0, false); h.Forca != 100 || h.Fase != "planejado" || h.TemHoje {
		t.Errorf("planejado: %+v", h)
	}
	// dia sem registro não muda a força; hoje em branco não quebra a sequência
	if h = faz("criar", "2027-01-04", 1, true, reg("2027-01-03", true)); h.Seguidos != 1 || len(h.Curva) != 2 || h.Hoje != "" || !h.TemHoje {
		t.Errorf("sem registro: %+v", h)
	}
	// uma vez no dia basta para contar como aconteceu
	if h = faz("quebrar", "2027-01-01", 1, false, reg("2027-01-01", true)); h.Hoje != "sim" || h.Forca != 100 {
		t.Errorf("caiu uma vez: %+v", h)
	}
}

func TestAnalisar(t *testing.T) {
	m, h1, h2 := 40, 390, 1430
	l := []Registro{
		{Data: "2027-01-28", Aconteceu: true, Minutos: &m, HoraMin: &h1, Contextos: []string{"Celular"}, Sentimentos: []string{"Preguiça"}},
		{Data: "2027-01-28", Aconteceu: true, HoraMin: &h2, Contextos: []string{"Celular"}},
		reg("2027-01-27", true, "Celular"), reg("2027-01-26", false), reg("2027-01-25", false), reg("2027-01-20", false, "Celular"), reg("2027-01-01", false), reg("2026-01-01", true),
	}
	a := analisar(l, "2027-01-28")
	if a.Registros != 7 || a.Vezes != 3 || a.MinutosMedia != 40 || a.Agora != 3 || a.Antes != 0 || !a.Compara {
		t.Errorf("contas: %+v", a)
	}
	if a.Faixas[1].N != 1 || a.Faixas[3].N != 1 || a.Semanas[7].Vezes != 3 || a.Semanas[7].Nao != 2 || a.DiasSemana[3].N != 2 {
		t.Errorf("quando: %+v %+v %+v", a.Faixas, a.Semanas, a.DiasSemana)
	}
	if len(a.Fatores) != 1 || a.Fatores[0] != (Fator{"Celular", 3, 4, 0, 3, "mais"}) {
		t.Errorf("fatores: %+v", a.Fatores)
	}
}
