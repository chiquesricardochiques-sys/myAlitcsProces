package core

import (
	"encoding/json"
	"time"
)

// -------------------------------------------------
// Catálogo (dados quase estáticos: etapas e plugins)
// -------------------------------------------------

type Etapa struct {
	ID        uint64 `json:"id"`
	Slug      string `json:"slug"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Ordem     int    `json:"ordem"`
}

type Plugin struct {
	ID        uint64   `json:"id"`
	Slug      string   `json:"slug"`
	Nome      string   `json:"nome"`
	Descricao string   `json:"descricao"`
	Icone     string   `json:"icone"`
	Cor       string   `json:"cor"`
	Grupo     string   `json:"grupo"`
	Ordem     int      `json:"ordem"`
	Etapas    []string `json:"etapas"` // slugs das etapas em que é útil
}

type Relacionado struct {
	Slug  string `json:"slug"`
	Nome  string `json:"nome"`
	Icone string `json:"icone"`
	Cor   string `json:"cor"`
	Tipo  string `json:"tipo"` // forte | sugere
	Pct   int    `json:"pct"`  // quanto pesa para este plugin (0-100)
}

type PluginDetalhe struct {
	Plugin
	Relacionados []Relacionado `json:"relacionados"`
}

type Relacao struct {
	Origem  string `json:"origem"`
	Destino string `json:"destino"`
	Tipo    string `json:"tipo"`
	Pct     int    `json:"pct"`
}

// -------------------------------------------------
// Projetos
// -------------------------------------------------

type Projeto struct {
	ID            uint64    `json:"id"`
	Nome          string    `json:"nome"`
	Descricao     string    `json:"descricao"`
	Status        string    `json:"status"`
	Etapa         string    `json:"etapa"` // slug
	EtapaNome     string    `json:"etapa_nome"`
	PluginsAtivos int       `json:"plugins_ativos"`
	CriadoEm      time.Time `json:"criado_em"`
	AtualizadoEm  time.Time `json:"atualizado_em"`
}

type PluginDoProjeto struct {
	Plugin
	Registros int       `json:"registros"`
	Sugeridos int       `json:"sugeridos"` // aguardando a pessoa aceitar ou dispensar
	LigadoEm  time.Time `json:"ligado_em"`
}

type Sugestao struct {
	Plugin
	Motivo string `json:"motivo"`
}

type Evento struct {
	ID        uint64          `json:"id"`
	ProjetoID uint64          `json:"projeto_id"`
	Tipo      string          `json:"tipo"`
	Origem    string          `json:"origem"`
	Dados     json.RawMessage `json:"dados"`
	CriadoEm  time.Time       `json:"criado_em"`
}

type ProjetoDetalhe struct {
	Projeto
	Plugins   []PluginDoProjeto `json:"plugins"`
	Sugestoes []Sugestao        `json:"sugestoes"`
	Eventos   []Evento          `json:"eventos"`
}

// Tudo que a capa do app precisa, numa chamada só.
type Inicio struct {
	Etapas   []Etapa   `json:"etapas"`
	Plugins  []Plugin  `json:"plugins"`
	Relacoes []Relacao `json:"relacoes"`
	Projetos []Projeto `json:"projetos"`
}

// -------------------------------------------------
// Entradas
// -------------------------------------------------

type CriarProjetoInput struct {
	Nome      string   `json:"nome"`
	Descricao string   `json:"descricao"`
	Plugins   []string `json:"plugins"` // slugs
}

type AtualizarProjetoInput struct {
	Nome      *string `json:"nome"`
	Descricao *string `json:"descricao"`
	Status    *string `json:"status"`
}

type EtapaInput struct {
	Etapa string `json:"etapa"`
}
