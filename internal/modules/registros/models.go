package registros

import "time"

// Status que qualquer tipo aceita além dos seus: o que um gatilho cria
// fica aguardando a pessoa aceitar ou dispensar.
const (
	StatusSugerido = "sugerido"
	StatusPrevisto = "previsto"
)

func statusPendente(s string) bool { return s == StatusSugerido || s == StatusPrevisto }

// -------------------------------------------------
// Definição do plugin (vem do banco, em memória)
// -------------------------------------------------

type Campo struct {
	Chave       string   `json:"chave"`
	Rotulo      string   `json:"rotulo"`
	Tipo        string   `json:"tipo"` // texto|longo|numero|dinheiro|data|selecao|booleano|link
	Opcoes      []string `json:"opcoes"`
	Obrigatorio bool     `json:"obrigatorio"`
	Ordem       int      `json:"ordem"`
	Destino     string   `json:"destino"` // dados|valor|data
}

type Tipo struct {
	ID           uint64   `json:"id"`
	Slug         string   `json:"slug"`
	Nome         string   `json:"nome"`
	NomePlural   string   `json:"nome_plural"`
	Pai          string   `json:"pai"` // slug do tipo de cima ("" na raiz)
	Nivel        int      `json:"nivel"`
	StatusLista  []string `json:"status_lista"`
	StatusPadrao string   `json:"status_padrao"`
	Privado      bool     `json:"privado"`
	Campos       []Campo  `json:"campos"`

	paiID uint64
}

type IndicadorDef struct {
	ID           uint64
	TipoID       uint64
	Slug         string
	Nome         string
	Calculo      string
	FiltroStatus []string
	Formato      string
}

type EventoDef struct {
	ID          uint64 `json:"-"`
	TipoID      uint64 `json:"-"`
	Evento      string `json:"evento"`
	Nome        string `json:"nome"`
	Quando      string `json:"quando"`
	StatusValor string `json:"status_valor,omitempty"`
	ExigeCampo  string `json:"-"`
	ExigeValor  string `json:"-"`
}

type Escuta struct {
	Evento    string `json:"evento"`
	Descricao string `json:"descricao"`
}

// -------------------------------------------------
// Conteúdo
// -------------------------------------------------

type Registro struct {
	ID               uint64         `json:"id"`
	ProjetoID        uint64         `json:"projeto_id"`
	Plugin           string         `json:"plugin"`
	Tipo             string         `json:"tipo"`
	PaiID            *uint64        `json:"pai_id"`
	Titulo           string         `json:"titulo"`
	Status           string         `json:"status"`
	Valor            *float64       `json:"valor"`
	DataRef          *string        `json:"data_ref"`
	Campos           map[string]any `json:"campos"`
	OrigemEvento     string         `json:"origem_evento,omitempty"`
	OrigemRegistroID *uint64        `json:"origem_registro_id,omitempty"`
	CriadoEm         time.Time      `json:"criado_em"`
	AtualizadoEm     time.Time      `json:"atualizado_em"`

	// uso interno
	pluginID uint64
	tipoID   uint64
	dados    map[string]any
}

type Indicador struct {
	Slug    string  `json:"slug"`
	Nome    string  `json:"nome"`
	Formato string  `json:"formato"` // numero|dinheiro|percentual
	Valor   float64 `json:"valor"`
}

type PluginInfo struct {
	Slug      string `json:"slug"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Icone     string `json:"icone"`
	Cor       string `json:"cor"`
	Grupo     string `json:"grupo"`
}

type Relacionado struct {
	PluginInfo
	Tipo string `json:"tipo"`
	Pct  int    `json:"pct"`
	// O outro plugin já está ligado a este projeto?
	Ligado bool `json:"ligado"`
}

// Tudo que a tela de um plugin precisa, numa chamada só.
type Tela struct {
	Plugin       PluginInfo    `json:"plugin"`
	Tipos        []Tipo        `json:"tipos"`
	Indicadores  []Indicador   `json:"indicadores"`
	Registros    []Registro    `json:"registros"`
	Relacionados []Relacionado `json:"relacionados"`
	Avisa        []EventoDef   `json:"avisa"`
	Escuta       []Escuta      `json:"escuta"`
}

// Item do painel "chegou a hora de" do projeto.
type Pendente struct {
	Registro
	PluginNome  string `json:"plugin_nome"`
	PluginCor   string `json:"plugin_cor"`
	PluginIcone string `json:"plugin_icone"`
	TipoNome    string `json:"tipo_nome"`
	Motivo      string `json:"motivo"`
}

// -------------------------------------------------
// Entradas
// -------------------------------------------------

type CriarInput struct {
	Tipo   string         `json:"tipo"`
	PaiID  *uint64        `json:"pai_id"`
	Titulo string         `json:"titulo"`
	Status string         `json:"status"`
	Campos map[string]any `json:"campos"`
}

type AtualizarInput struct {
	Titulo *string        `json:"titulo"`
	Status *string        `json:"status"`
	Campos map[string]any `json:"campos"` // só o que mudou; null apaga o campo
}
