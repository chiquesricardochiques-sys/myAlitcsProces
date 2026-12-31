// Pacote horarios: tudo o que tem dia e hora na vida da pessoa (agenda e grade
// de estudo) e a detecção de choques entre eles. A lógica é pura (sem banco);
// o acesso ao banco fica em store.go.
package horarios

import (
	"sort"
	"time"
)

const layout = "2006-01-02"

const (
	OrigemAgenda   = "agenda"
	OrigemEstudo   = "estudo"
	OrigemProjetos = "projetos"
)

// Um acontecimento em um dia.
type Item struct {
	Origem      string `json:"origem"`
	ID          uint64 `json:"id"`
	Titulo      string `json:"titulo"`
	Sub         string `json:"sub,omitempty"`
	Cor         string `json:"cor,omitempty"`
	Data        string `json:"data"`
	InicioMin   int    `json:"inicio_min"` // -1 = sem horário
	DuracaoMin  int    `json:"duracao_min"`
	Obrigatorio bool   `json:"obrigatorio"`
	Repete      bool   `json:"repete"`
	Estado      string `json:"estado,omitempty"` // feito | pulado
	Local       string `json:"local,omitempty"`
	TemaID      uint64 `json:"tema_id,omitempty"`
	ProjetoID   uint64 `json:"projeto_id,omitempty"`
	Conflito    bool   `json:"conflito"`
}

// Como o banco guarda: um dia só (Data) ou toda semana (DiaSemana, 0=domingo).
type Regra struct {
	Data       string
	DiaSemana  int // -1 quando não repete
	APartir    string
	Ate        string
	InicioMin  int
	DuracaoMin int
}

// O que a pessoa está querendo marcar.
type Candidato struct {
	Data          string
	Repete        bool
	Ate           string
	InicioMin     int
	DuracaoMin    int
	IgnorarOrigem string // ao editar, o próprio item não conta como choque
	IgnorarID     uint64
}

// Quantos dias à frente se confere um horário que se repete.
const JanelaRepeticao = 28

func Parse(s string) (time.Time, bool) {
	t, err := time.Parse(layout, s)
	return t, err == nil
}

func Fmt(t time.Time) string { return t.Format(layout) }

func SomaDias(s string, n int) string {
	t, ok := Parse(s)
	if !ok {
		return s
	}
	return Fmt(t.AddDate(0, 0, n))
}

// Datas em que a regra acontece dentro de [de, ate].
func Expandir(r Regra, de, ate string) []string {
	if r.DiaSemana < 0 {
		if r.Data >= de && r.Data <= ate && r.Data != "" {
			return []string{r.Data}
		}
		return nil
	}
	d, ok1 := Parse(de)
	fim, ok2 := Parse(ate)
	if !ok1 || !ok2 {
		return nil
	}
	var out []string
	for !d.After(fim) {
		s := Fmt(d)
		if int(d.Weekday()) == r.DiaSemana && (r.APartir == "" || s >= r.APartir) && (r.Ate == "" || s <= r.Ate) {
			out = append(out, s)
		}
		d = d.AddDate(0, 0, 1)
	}
	return out
}

// Dois intervalos [ini, ini+dur) se encostam? Terminar às 10:00 e começar às
// 10:00 não é choque.
func Sobrepoe(aIni, aDur, bIni, bDur int) bool {
	return aIni < bIni+bDur && bIni < aIni+aDur
}

// Dias a conferir para o candidato.
func (c Candidato) Datas() []string {
	if !c.Repete {
		return []string{c.Data}
	}
	fim := SomaDias(c.Data, JanelaRepeticao-1)
	if c.Ate != "" && c.Ate < fim {
		fim = c.Ate
	}
	return Expandir(Regra{DiaSemana: weekday(c.Data), APartir: c.Data, Ate: c.Ate, InicioMin: c.InicioMin, DuracaoMin: c.DuracaoMin}, c.Data, fim)
}

func weekday(s string) int {
	t, ok := Parse(s)
	if !ok {
		return 0
	}
	return int(t.Weekday())
}

// Itens que batem com o candidato (um por item; guarda o primeiro dia do choque).
func Conflitos(itens []Item, c Candidato) []Item {
	datas := map[string]bool{}
	for _, d := range c.Datas() {
		datas[d] = true
	}
	vistos := map[string]bool{}
	var out []Item
	for _, it := range itens {
		if !datas[it.Data] || it.InicioMin < 0 || it.Estado == "pulado" {
			continue
		}
		if it.Origem == c.IgnorarOrigem && it.ID == c.IgnorarID && c.IgnorarID != 0 {
			continue
		}
		if !Sobrepoe(c.InicioMin, c.DuracaoMin, it.InicioMin, it.DuracaoMin) {
			continue
		}
		k := it.Origem + "|" + uitoa(it.ID)
		if vistos[k] {
			continue
		}
		vistos[k] = true
		out = append(out, it)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Data != out[j].Data {
			return out[i].Data < out[j].Data
		}
		return out[i].InicioMin < out[j].InicioMin
	})
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

// Marca Conflito nos itens que se sobrepõem a outro do mesmo dia.
// Devolve quantos itens ficaram marcados.
func MarcarConflitos(itens []Item) int {
	porDia := map[string][]int{}
	for i := range itens {
		itens[i].Conflito = false
		if itens[i].InicioMin >= 0 && itens[i].Estado != "pulado" {
			porDia[itens[i].Data] = append(porDia[itens[i].Data], i)
		}
	}
	n := 0
	for _, idx := range porDia {
		for a := 0; a < len(idx); a++ {
			for b := a + 1; b < len(idx); b++ {
				x, y := &itens[idx[a]], &itens[idx[b]]
				if Sobrepoe(x.InicioMin, x.DuracaoMin, y.InicioMin, y.DuracaoMin) {
					if !x.Conflito {
						x.Conflito = true
						n++
					}
					if !y.Conflito {
						y.Conflito = true
						n++
					}
				}
			}
		}
	}
	return n
}

// Ordena por dia e hora (sem horário no fim do dia).
func Ordenar(itens []Item) {
	sort.SliceStable(itens, func(i, j int) bool {
		a, b := itens[i], itens[j]
		if a.Data != b.Data {
			return a.Data < b.Data
		}
		ai, bi := a.InicioMin, b.InicioMin
		if ai < 0 {
			ai = 24 * 60
		}
		if bi < 0 {
			bi = 24 * 60
		}
		if ai != bi {
			return ai < bi
		}
		return a.ID < b.ID
	})
}

func uitoa(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// "14:30" – "15:15"
func Hora(min int) string {
	h, m := min/60, min%60
	return string([]byte{byte('0' + h/10), byte('0' + h%10), ':', byte('0' + m/10), byte('0' + m%10)})
}
