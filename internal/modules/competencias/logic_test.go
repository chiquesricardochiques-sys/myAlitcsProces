package competencias

import (
	"math"
	"testing"
)

func perto(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestPotencial(t *testing.T) {
	pesos := []Peso{{1, 50}, {2, 30}, {3, 20}}
	notas := map[uint64]int{1: 10, 2: 5, 3: 0}

	p := CalcularPotencial(pesos, notas, nil)
	if !perto(p.Atual, 65) || !perto(p.Teto, 100) { // 50 + 15 + 0
		t.Fatalf("potencial = %+v", p)
	}

	// desativar a competência 1: o teto cai 50 e o atual perde 50
	p2 := CalcularPotencial(pesos, notas, map[uint64]bool{1: true})
	if !perto(p2.Atual, 15) || !perto(p2.Teto, 50) {
		t.Fatalf("sem 1 = %+v", p2)
	}
	if q := Queda(pesos[0], 10); !perto(q, 50) {
		t.Fatalf("queda = %v", q)
	}
}

func TestPotencialTodasMaximas(t *testing.T) {
	pesos := []Peso{{1, 60}, {2, 40}}
	p := CalcularPotencial(pesos, map[uint64]int{1: 10, 2: 10}, nil)
	if !perto(p.Atual, 100) {
		t.Fatalf("100%% esperado, veio %v", p.Atual)
	}
}

func TestNotaForaDoLimite(t *testing.T) {
	p := CalcularPotencial([]Peso{{1, 100}}, map[uint64]int{1: 99}, nil)
	if !perto(p.Atual, 100) {
		t.Fatalf("nota acima de 10 deve ser limitada, veio %v", p.Atual)
	}
}

func TestRevisao(t *testing.T) {
	if r := CalcularRevisao("", 90, "2026-12-31"); r.Status != "sem_nota" {
		t.Errorf("sem nota: %+v", r)
	}
	if r := CalcularRevisao("2026-12-01", 90, "2026-12-31"); r.Status != "em_dia" || r.Proxima != "2027-03-01" {
		t.Errorf("em dia: %+v", r)
	}
	if r := CalcularRevisao("2026-10-10", 90, "2026-12-31"); r.Status != "breve" || r.Dias != 8 {
		t.Errorf("breve: %+v", r)
	}
	if r := CalcularRevisao("2026-06-01", 90, "2026-12-31"); r.Status != "vencida" || r.Dias >= 0 {
		t.Errorf("vencida: %+v", r)
	}
}

func TestLacuna(t *testing.T) {
	n := 4
	if Lacuna(&n, 7) != 3 || Lacuna(nil, 7) != 0 {
		t.Error("lacuna errada")
	}
	m := 9
	if Lacuna(&m, 7) != 0 {
		t.Error("acima da meta não tem lacuna")
	}
}
