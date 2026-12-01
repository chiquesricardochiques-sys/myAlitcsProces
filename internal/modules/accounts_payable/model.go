package accountspayable

import "time"

// ContaPagar — Contas a pagar: valores que você precisa pagar.
type ContaPagar struct {
	ID             int64     `json:"id"`
	Descricao      string    `json:"descricao"`
	Beneficiario   string    `json:"beneficiario"`
	ValorTotal     float64   `json:"valor_total"`
	ValorPago      float64   `json:"valor_pago"`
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

// ContaPagarInput são os dados recebidos no insert e no update.
type ContaPagarInput struct {
	Descricao      string  `json:"descricao"`
	Beneficiario   string  `json:"beneficiario"`
	ValorTotal     float64 `json:"valor_total"`
	ValorPago      float64 `json:"valor_pago"`
	Vencimento     *string `json:"vencimento"`
	FormaPagamento string  `json:"forma_pagamento"`
	Parcelas       int     `json:"parcelas"`
	Status         string  `json:"status"`
	Observacoes    string  `json:"observacoes"`
}
