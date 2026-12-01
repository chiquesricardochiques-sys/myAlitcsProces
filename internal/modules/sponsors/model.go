package sponsors

import "time"

// Patrocinador — Patrocinadores: pessoas ou organizações que oferecem apoio, recursos ou investimentos.
type Patrocinador struct {
	ID           int64     `json:"id"`
	Nome         string    `json:"nome"`
	TipoPessoa   string    `json:"tipo_pessoa"`
	TipoApoio    string    `json:"tipo_apoio"`
	Descricao    string    `json:"descricao"`
	Email        string    `json:"email"`
	Telefone     string    `json:"telefone"`
	Status       string    `json:"status"`
	DataInicio   *string   `json:"data_inicio"`
	DataFim      *string   `json:"data_fim"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// PatrocinadorInput são os dados recebidos no insert e no update.
type PatrocinadorInput struct {
	Nome       string  `json:"nome"`
	TipoPessoa string  `json:"tipo_pessoa"`
	TipoApoio  string  `json:"tipo_apoio"`
	Descricao  string  `json:"descricao"`
	Email      string  `json:"email"`
	Telefone   string  `json:"telefone"`
	Status     string  `json:"status"`
	DataInicio *string `json:"data_inicio"`
	DataFim    *string `json:"data_fim"`
}
