package itens

import (
	"encoding/json"
	"time"
)

type PluginInfo struct {
	ID    uint64 `json:"-"`
	Slug  string `json:"slug"`
	Nome  string `json:"nome"`
	Icone string `json:"icone"`
	Cor   string `json:"cor"`
}

type Item struct {
	ID           uint64          `json:"id"`
	ProjetoID    uint64          `json:"projeto_id"`
	PluginSlug   string          `json:"plugin"`
	Titulo       string          `json:"titulo"`
	Descricao    string          `json:"descricao"`
	Status       string          `json:"status"`
	Prioridade   string          `json:"prioridade"`
	Prazo        *string         `json:"prazo"` // YYYY-MM-DD ou null
	Dados        json.RawMessage `json:"dados"`
	CriadoEm     time.Time       `json:"criado_em"`
	AtualizadoEm time.Time       `json:"atualizado_em"`

	pluginID uint64
}

type Resumo struct {
	Total       int `json:"total"`
	Pendente    int `json:"pendente"`
	EmAndamento int `json:"em_andamento"`
	Concluido   int `json:"concluido"`
	Arquivado   int `json:"arquivado"`
}

type Lista struct {
	Plugin PluginInfo `json:"plugin"`
	Resumo Resumo     `json:"resumo"`
	Itens  []Item     `json:"itens"`
}

type CriarInput struct {
	Titulo     string          `json:"titulo"`
	Descricao  string          `json:"descricao"`
	Prioridade string          `json:"prioridade"`
	Prazo      string          `json:"prazo"`
	Dados      json.RawMessage `json:"dados"`
}

// Campos nulos = não mudam. prazo "" = remove o prazo.
type AtualizarInput struct {
	Titulo     *string         `json:"titulo"`
	Descricao  *string         `json:"descricao"`
	Status     *string         `json:"status"`
	Prioridade *string         `json:"prioridade"`
	Prazo      *string         `json:"prazo"`
	Dados      json.RawMessage `json:"dados"`
}
