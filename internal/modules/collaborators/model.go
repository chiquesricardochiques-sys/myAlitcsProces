package collaborators

import "time"

// Colaborador — Colaboradores: pessoas do dia a dia ou que fazem parte de um projeto.
type Colaborador struct {
	ID           int64     `json:"id"`
	Nome         string    `json:"nome"`
	Email        string    `json:"email"`
	Telefone     string    `json:"telefone"`
	Funcao       string    `json:"funcao"`
	Tipo         string    `json:"tipo"`
	Observacoes  string    `json:"observacoes"`
	Status       string    `json:"status"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// ColaboradorInput são os dados recebidos no insert e no update.
type ColaboradorInput struct {
	Nome        string `json:"nome"`
	Email       string `json:"email"`
	Telefone    string `json:"telefone"`
	Funcao      string `json:"funcao"`
	Tipo        string `json:"tipo"`
	Observacoes string `json:"observacoes"`
	Status      string `json:"status"`
}
