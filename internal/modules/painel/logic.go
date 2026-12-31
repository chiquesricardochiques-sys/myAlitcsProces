package painel

import (
	"sort"
	"strconv"
	"time"
)

const layout = "2006-01-02"

// Severidade -> camada de profundidade na capa (0 = na frente: agora).
const (
	Critica = "critica"
	Atencao = "atencao"
	Info    = "info"
)

func camadaDe(sev string) int {
	switch sev {
	case Critica:
		return 0
	case Atencao:
		return 1
	default:
		return 2
	}
}

func rank(sev string) int { return camadaDe(sev) }

// Status que significam "ainda falta fazer algo" (vocabulário dos 21 plugins).
var abertos = map[string]bool{
	"solta": true, "tratando": true, "rascunho": true, "planejado": true, "aberto": true, "aberta": true,
	"pensada": true, "ideia": true, "a_fazer": true, "fazendo": true, "atrasada": true, "atrasado": true,
	"vencendo": true, "pendente": true, "revisar": true, "em_analise": true, "levantada": true,
	"em_teste": true, "nova": true, "qualificada": true, "proposta_enviada": true, "a_estudar": true,
	"estudando": true, "lacuna": true, "mapeado": true, "trabalhando": true, "a_atingir": true,
	"em_andamento": true, "em_construcao": true, "novo": true, "em_contato": true, "agendada": true,
	"estourada": true, "produzindo": true, "rodando": true, "em_conversa": true, "enviada": true,
	"oferecida": true, "ajustar": true,
}

// Aberto diz se o status ainda pede algo de você.
func Aberto(status string) bool { return abertos[status] }

var vencidosPorStatus = map[string]bool{"atrasada": true, "atrasado": true, "estourada": true}

// Tipos de situação de um registro.
const (
	KAtrasado   = "atrasado"
	KVencendo   = "vencendo"
	KAguardando = "aguardando"
	KParado     = "parado"
)

const (
	JanelaVencendo = 7  // dias
	DiasParado     = 7  // item parado no início
	DiasProjeto    = 14 // projeto sem movimento
)

func parse(s string) (time.Time, bool) {
	t, err := time.Parse(layout, s)
	return t, err == nil
}

func diasEntre(de, ate string) int {
	a, ok1 := parse(de)
	b, ok2 := parse(ate)
	if !ok1 || !ok2 {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

func somaDias(d string, n int) string {
	t, ok := parse(d)
	if !ok {
		return d
	}
	return t.AddDate(0, 0, n).Format(layout)
}

// O que um registro pede de você. "" = nada.
func ClassificarRegistro(status, statusPadrao string, qtdStatus int, dataRef, atualizadoEm, hoje string) string {
	if status == "sugerido" || status == "previsto" {
		return KAguardando
	}
	aberto := abertos[status]
	if vencidosPorStatus[status] {
		return KAtrasado
	}
	if aberto && dataRef != "" {
		if dataRef < hoje {
			return KAtrasado
		}
		if dataRef <= somaDias(hoje, JanelaVencendo) {
			return KVencendo
		}
	}
	if aberto && status == statusPadrao && qtdStatus > 1 && atualizadoEm != "" && diasEntre(atualizadoEm, hoje) >= DiasParado {
		return KParado
	}
	return ""
}

// Severidade do indicador de um grupo de registros.
func SeveridadeRegistros(kind string, idadeMax int) string {
	switch kind {
	case KAtrasado:
		return Critica
	case KVencendo:
		return Atencao
	case KAguardando:
		if idadeMax >= 3 {
			return Atencao
		}
		return Info
	case KParado:
		if idadeMax >= 14 {
			return Atencao
		}
		return Info
	}
	return Info
}

// Encontro de estudo: atrasado = crítico, hoje = atenção, em até 2 dias = informação.
func SeveridadeEncontro(dias int) (string, bool) {
	switch {
	case dias < 0:
		return Critica, true
	case dias == 0:
		return Atencao, true
	case dias <= 2:
		return Info, true
	}
	return "", false
}

// Tema esfriando: estreia feita, não concluído e sem estudar há `limite` dias.
func Esfriando(ultimoEstudo string, estreiaFeita bool, progresso int, hoje string, limite int) (int, bool) {
	if !estreiaFeita || progresso >= 100 || ultimoEstudo == "" {
		return 0, false
	}
	d := diasEntre(ultimoEstudo, hoje)
	return d, d >= limite
}

// Meta da semana: quanto já devia ter sido estudado até hoje (proporcional ao dia da semana).
// Retorna (esperado, atrasado). Só cobra a partir de quarta-feira.
func MetaSemana(metaMin, feitoMin int, hoje string) (int, bool) {
	t, ok := parse(hoje)
	if !ok || metaMin <= 0 {
		return 0, false
	}
	dia := (int(t.Weekday())+6)%7 + 1 // seg=1 ... dom=7
	esperado := metaMin * dia / 7
	return esperado, dia >= 3 && feitoMin*2 < esperado
}

// Ordena: severidade (agora primeiro), depois quantidade, depois id (estável).
func Ordenar(l []Indicador) {
	sort.SliceStable(l, func(i, j int) bool {
		if rank(l[i].Severidade) != rank(l[j].Severidade) {
			return rank(l[i].Severidade) < rank(l[j].Severidade)
		}
		if l[i].N != l[j].N {
			return l[i].N > l[j].N
		}
		return l[i].ID < l[j].ID
	})
}

func plural(n int, um, varios string) string {
	if n == 1 {
		return "1 " + um
	}
	return strconv.Itoa(n) + " " + varios
}
