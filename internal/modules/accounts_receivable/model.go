package accountsreceivable

import "time"

// ContaReceber — Contas a receber: valores que você tem para receber.
type ContaReceber struct {
	ID             int64     `json:"id"`
	Descricao      string    `json:"descricao"`
	Origem         string    `json:"origem"`
	Pagador        string    `json:"pagador"`
	ValorTotal     float64   `json:"valor_total"`
	ValorRecebido  float64   `json:"valor_recebido"`
	Vencimento     *string   `json:"vencimento"`
	FormaPagamento string    `json:"forma_pagamento"`
	Parcelas       int       `json:"parcelas"`
	Status         string    `json:"status"`
	Observacoes    string    `json:"observacoes"`
	ValorPendente  float64   `json:"valor_pendente"`
	EmAtraso       bool      `json:"em_atraso"`
	CriadoEm       time.Time `json:"criado_em"`
	AtualizadoEm   time.Time `json:"atualizado_em"`
}

// ContaReceberInput são os dados recebidos no insert e no update.
type ContaReceberInput struct {
	Descricao      string  `json:"descricao"`
	Origem         string  `json:"origem"`
	Pagador        string  `json:"pagador"`
	ValorTotal     float64 `json:"valor_total"`
	ValorRecebido  float64 `json:"valor_recebido"`
	Vencimento     *string `json:"vencimento"`
	FormaPagamento string  `json:"forma_pagamento"`
	Parcelas       int     `json:"parcelas"`
	Status         string  `json:"status"`
	Observacoes    string  `json:"observacoes"`
}
