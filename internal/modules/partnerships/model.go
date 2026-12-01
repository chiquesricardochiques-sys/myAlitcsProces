package partnerships

import "time"

// Parceria — Parcerias: pessoas ou empresas que dão suporte ou ajudam a fazer algo no dia a dia.
type Parceria struct {
	ID                int64     `json:"id"`
	Nome              string    `json:"nome"`
	TipoPessoa        string    `json:"tipo_pessoa"`
	Contexto          string    `json:"contexto"`
	Descricao         string    `json:"descricao"`
	Objetivo          string    `json:"objetivo"`
	ResultadoEsperado string    `json:"resultado_esperado"`
	Email             string    `json:"email"`
	Telefone          string    `json:"telefone"`
	Status            string    `json:"status"`
	DataInicio        *string   `json:"data_inicio"`
	DataFim           *string   `json:"data_fim"`
	CriadoEm          time.Time `json:"criado_em"`
	AtualizadoEm      time.Time `json:"atualizado_em"`
}

// ParceriaInput são os dados recebidos no insert e no update.
type ParceriaInput struct {
	Nome              string  `json:"nome"`
	TipoPessoa        string  `json:"tipo_pessoa"`
	Contexto          string  `json:"contexto"`
	Descricao         string  `json:"descricao"`
	Objetivo          string  `json:"objetivo"`
	ResultadoEsperado string  `json:"resultado_esperado"`
	Email             string  `json:"email"`
	Telefone          string  `json:"telefone"`
	Status            string  `json:"status"`
	DataInicio        *string `json:"data_inicio"`
	DataFim           *string `json:"data_fim"`
}
