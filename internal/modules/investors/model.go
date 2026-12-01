package investors

import "time"

// Investidor — Investidores: pessoas ou organizações que aplicam recursos em projetos ou negócios.
type Investidor struct {
	ID           int64     `json:"id"`
	Nome         string    `json:"nome"`
	TipoPessoa   string    `json:"tipo_pessoa"`
	Email        string    `json:"email"`
	Telefone     string    `json:"telefone"`
	Observacoes  string    `json:"observacoes"`
	Status       string    `json:"status"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// InvestidorInput são os dados recebidos no insert e no update.
type InvestidorInput struct {
	Nome        string `json:"nome"`
	TipoPessoa  string `json:"tipo_pessoa"`
	Email       string `json:"email"`
	Telefone    string `json:"telefone"`
	Observacoes string `json:"observacoes"`
	Status      string `json:"status"`
}
