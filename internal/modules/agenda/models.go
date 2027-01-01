package agenda

import "gestor-api/internal/horarios"

type Compromisso struct {
	ID          uint64 `json:"id"`
	Titulo      string `json:"titulo"`
	Categoria   string `json:"categoria"`
	Local       string `json:"local"`
	Obs         string `json:"obs"`
	Obrigatorio bool   `json:"obrigatorio"`
	Data        string `json:"data"`
	Repete      bool   `json:"repete"`
	Ate         string `json:"ate"`
	InicioMin   int    `json:"inicio_min"`
	DuracaoMin  int    `json:"duracao_min"`
	Quando
}

// O que a agenda nova acrescenta. Quem não manda "rotina" (o aplicativo antigo)
// continua funcionando como antes, e não apaga o que foi feito pelo novo.
type Quando struct {
	PlanoID uint64   `json:"plano_id"`
	Rotina  *string  `json:"rotina"` // "" | dia | semana | mes
	Dias    []string `json:"dias"`   // dom seg ter qua qui sex sab
	DiaMes  int      `json:"dia_mes"`
	Vezes   int      `json:"vezes"` // 0 = sem limite
	SemHora bool     `json:"sem_hora"`
}

type Entrada struct {
	Titulo      string `json:"titulo"`
	Categoria   string `json:"categoria"`
	Local       string `json:"local"`
	Obs         string `json:"obs"`
	Obrigatorio bool   `json:"obrigatorio"`
	Data        string `json:"data"`
	Repete      bool   `json:"repete"`
	Ate         string `json:"ate"`
	InicioMin   int    `json:"inicio_min"`
	DuracaoMin  int    `json:"duracao_min"`
	Forcar      bool   `json:"forcar"` // marcar mesmo com choque de horário
	Quando
}

type MarcaEntrada struct {
	Data   string `json:"data"`
	Estado string `json:"estado"` // feito | pulado | "" (desfaz)
	Motivo string `json:"motivo"` // só para pulado
	Nota   string `json:"nota"`
}

type Dia struct {
	Data      string          `json:"data"`
	Itens     []horarios.Item `json:"itens"`
	Conflitos int             `json:"conflitos"`
}

type Semana struct {
	Hoje      string `json:"hoje"`
	De        string `json:"de"`
	Ate       string `json:"ate"`
	Dias      []Dia  `json:"dias"`
	Conflitos int    `json:"conflitos"`
}

var Categorias = map[string]bool{
	"trabalho": true, "saude": true, "familia": true, "estudo": true,
	"financeiro": true, "social": true, "casa": true, "outro": true,
}

// O cabeçalho: uma coisa grande, com o espaço dela na linha do tempo.
type PlanoEntrada struct {
	Titulo    string `json:"titulo"`
	Objetivo  string `json:"objetivo"`
	Categoria string `json:"categoria"`
	Inicio    string `json:"inicio"`
	Fim       string `json:"fim"`    // vazio = sem data para acabar
	Status    string `json:"status"` // ativo | pausado | concluido
	TemaID    uint64 `json:"tema_id"`
	ProjetoID uint64 `json:"projeto_id"`
}

// Contagem dos dias: o que foi pulado não entra.
type Contagem struct {
	Feitos    int  `json:"feitos"`
	NaoFeitos int  `json:"nao_feitos"`
	AteHoje   int  `json:"ate_hoje"` // quantos já deviam ter acontecido
	Total     *int `json:"total"`    // null = não tem fim
}

type Plano struct {
	ID uint64 `json:"id"`
	PlanoEntrada
	TemaNome    string   `json:"tema_nome"`
	ProjetoNome string   `json:"projeto_nome"`
	Registros   int      `json:"registros"`
	Categorias  []string `json:"categorias"`
	Contagem
	Lista []Registro `json:"lista"`
}

// Um registro com o andamento dele (dentro de um plano ou rotina solta).
type Registro struct {
	Compromisso
	Contagem
	Proxima string     `json:"proxima"`
	Ultima  string     `json:"ultima"` // último dia em que acontece; vazio = não tem fim
	DiaADia []DiaMarca `json:"dia_a_dia,omitempty"`
}

type PlanoCompleto struct {
	Plano
	Proximos []horarios.Item `json:"proximos"` // 14 dias, com estudos e prazos ligados
}

type DiaMarca struct {
	Data   string `json:"data"`
	Estado string `json:"estado"`
	Motivo string `json:"motivo,omitempty"`
	Nota   string `json:"nota,omitempty"`
}

// Por que não deu. O texto livre fica na nota.
var Motivos = map[string]bool{"imprevisto": true, "sem_tempo": true, "sem_disposicao": true, "nao_quis": true, "outro": true}

// ---------- avaliação ----------

type Placar struct {
	Previstos   int `json:"previstos"`
	Feitos      int `json:"feitos"`
	NaoFeitos   int `json:"nao_feitos"`
	SemRegistro int `json:"sem_registro"` // passou e ninguém disse o que houve
}

type Fatia struct {
	Nome string `json:"nome"`
	ID   uint64 `json:"id,omitempty"`
	Placar
}

type Avaliacao struct {
	De  string `json:"de"`
	Ate string `json:"ate"`
	Placar
	Semanas     []Fatia         `json:"semanas"` // nome = segunda-feira
	DiasSemana  []Fatia         `json:"dias_semana"`
	Planos      []Fatia         `json:"planos"`
	Itens       []Fatia         `json:"itens"`
	Motivos     map[string]int  `json:"motivos"`
	Ocorrencias []horarios.Item `json:"ocorrencias"`
	Pendentes   []horarios.Item `json:"pendentes"` // os últimos sem registro, para marcar
}
