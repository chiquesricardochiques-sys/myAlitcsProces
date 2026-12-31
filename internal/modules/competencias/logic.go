package competencias

import "time"

const layout = "2006-01-02"

// Peso de uma competência em um plugin (a soma por plugin é 100).
type Peso struct {
	CompetenciaID uint64
	Pct           int
}

// Resultado do cálculo de potencial de um plugin.
type Potencial struct {
	Atual float64 // 0-100: soma de peso x nota/10 das competências ativas
	Teto  float64 // 0-100: o máximo possível sem as desativadas
}

// Potencial do plugin. `sem` são as competências desativadas na simulação.
// Competência sem nota conta como 0 (ainda não desenvolvida).
func CalcularPotencial(pesos []Peso, notas map[uint64]int, sem map[uint64]bool) Potencial {
	var p Potencial
	for _, w := range pesos {
		if sem[w.CompetenciaID] {
			continue
		}
		n := notas[w.CompetenciaID]
		if n < 0 {
			n = 0
		}
		if n > 10 {
			n = 10
		}
		p.Atual += float64(w.Pct) * float64(n) / 10
		p.Teto += float64(w.Pct)
	}
	return p
}

// Quanto o plugin perde se esta competência for desativada (do que ele tem hoje).
func Queda(w Peso, nota int) float64 {
	if nota < 0 {
		nota = 0
	}
	if nota > 10 {
		nota = 10
	}
	return float64(w.Pct) * float64(nota) / 10
}

// Status da revisão a longo prazo.
type Revisao struct {
	Proxima string // data da próxima revisão ("" se nunca avaliada)
	Dias    int    // dias até a revisão (negativo = vencida)
	Status  string // sem_nota | vencida | breve | em_dia
}

const JanelaBreve = 14

func CalcularRevisao(ultima string, intervalo int, hoje string) Revisao {
	if ultima == "" {
		return Revisao{Status: "sem_nota"}
	}
	u, err := time.Parse(layout, ultima)
	if err != nil {
		return Revisao{Status: "sem_nota"}
	}
	h, err := time.Parse(layout, hoje)
	if err != nil {
		return Revisao{Status: "sem_nota"}
	}
	if intervalo < 1 {
		intervalo = 90
	}
	prox := u.AddDate(0, 0, intervalo)
	dias := int(prox.Sub(h).Hours() / 24)
	r := Revisao{Proxima: prox.Format(layout), Dias: dias}
	switch {
	case dias < 0:
		r.Status = "vencida"
	case dias <= JanelaBreve:
		r.Status = "breve"
	default:
		r.Status = "em_dia"
	}
	return r
}

// Distância até a meta (0 se já atingiu ou se não há nota).
func Lacuna(nota *int, meta int) int {
	if nota == nil {
		return 0
	}
	if d := meta - *nota; d > 0 {
		return d
	}
	return 0
}
