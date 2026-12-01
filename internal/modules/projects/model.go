package projects

import "time"

type Project struct {
	ID           int64     `json:"id"`
	Nome         string    `json:"nome"`
	Descricao    string    `json:"descricao"`
	Status       string    `json:"status"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// Dados recebidos no insert e no update.
type ProjectInput struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Status    string `json:"status"`
}
