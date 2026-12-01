package investments

import "time"

// Investimento — Investimentos e arrecadações: registro de cada aporte ou valor arrecadado.
type Investimento struct {
	ID              int64     `json:"id"`
	Tipo            string    `json:"tipo"`
	Descricao       string    `json:"descricao"`
	Origem          string    `json:"origem"`
	InvestidorID    *int64    `json:"investidor_id"`
	ProjetoID       *int64    `json:"projeto_id"`
	Valor           float64   `json:"valor"`
	DataRecebimento *string   `json:"data_recebimento"`
	FormaPagamento  string    `json:"forma_pagamento"`
	Status          string    `json:"status"`
	Observacoes     string    `json:"observacoes"`
	CriadoEm        time.Time `json:"criado_em"`
	AtualizadoEm    time.Time `json:"atualizado_em"`
}

// InvestimentoInput são os dados recebidos no insert e no update.
type InvestimentoInput struct {
	Tipo            string  `json:"tipo"`
	Descricao       string  `json:"descricao"`
	Origem          string  `json:"origem"`
	InvestidorID    *int64  `json:"investidor_id"`
	ProjetoID       *int64  `json:"projeto_id"`
	Valor           float64 `json:"valor"`
	DataRecebimento *string `json:"data_recebimento"`
	FormaPagamento  string  `json:"forma_pagamento"`
	Status          string  `json:"status"`
	Observacoes     string  `json:"observacoes"`
}
