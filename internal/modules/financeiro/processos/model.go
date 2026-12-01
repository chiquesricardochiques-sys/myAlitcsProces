package processos

type FinanceiroProcesso struct {
	ID             int64   `json:"id"`
	ProjetoID       int64   `json:"projeto_id"`
	ProcessoID      int64   `json:"processo_id"`
	ProjetoNome     string  `json:"projeto_nome"`
	ProcessoNome    string  `json:"processo_nome"`

	ValorPlanejado float64 `json:"valor_planejado"`
	ValorGasto     float64 `json:"valor_gasto"`
	ValorReservado float64 `json:"valor_reservado"`
	ValorSaido     float64 `json:"valor_saido"`

	Saldo          float64 `json:"saldo"`
	Disponivel     float64 `json:"disponivel"`

	Moeda          string  `json:"moeda"`
	Observacao     string  `json:"observacao"`
}

type AtualizarFinanceiroProcessoRequest struct {
	ValorPlanejado float64 `json:"valor_planejado"`
	Observacao     string  `json:"observacao"`
}

// =========================================================
// CONTAS
// =========================================================

type ContaProcesso struct {
	ID                int64   `json:"id"`
	ProcessoID        int64   `json:"processo_id"`
	Tipo              string  `json:"tipo"`
	Descricao          string  `json:"descricao"`
	PessoaNome         string  `json:"pessoa_nome"`
	Documento          string  `json:"documento"`
	ValorTotal        float64 `json:"valor_total"`
	QuantidadeParcelas int     `json:"quantidade_parcelas"`
	DataEmissao       string  `json:"data_emissao"`
	Observacao        string  `json:"observacao"`
	Status             string  `json:"status"`
	TotalPago          float64 `json:"total_pago"`
	TotalPendente      float64 `json:"total_pendente"`
}

type CriarContaProcessoRequest struct {
	Tipo              string  `json:"tipo"`
	Descricao          string  `json:"descricao"`
	PessoaNome        string  `json:"pessoa_nome"`
	Documento         string  `json:"documento"`
	ValorTotal        float64 `json:"valor_total"`
	QuantidadeParcelas int     `json:"quantidade_parcelas"`
	DataEmissao      string  `json:"data_emissao"`
	Observacao       string  `json:"observacao"`
}

// =========================================================
// PARCELAS
// =========================================================

type ParcelaProcesso struct {
	ID             int64   `json:"id"`
	ContaID        int64   `json:"conta_id"`
	NumeroParcela  int     `json:"numero_parcela"`
	ValorParcela   float64 `json:"valor_parcela"`
	ValorPago      float64 `json:"valor_pago"`
	ValorPendente  float64 `json:"valor_pendente"`
	DataVencimento string  `json:"data_vencimento"`
	Status          string  `json:"status"`
	Observacao     string  `json:"observacao"`
}

type CriarParcelaProcessoRequest struct {
	NumeroParcela  int     `json:"numero_parcela"`
	ValorParcela   float64 `json:"valor_parcela"`
	DataVencimento string  `json:"data_vencimento"`
	Observacao     string  `json:"observacao"`
}

// =========================================================
// PAGAMENTOS
// =========================================================

type PagamentoProcesso struct {
	ID             int64   `json:"id"`
	ParcelaID      int64   `json:"parcela_id"`
	Valor          float64 `json:"valor"`
	DataPagamento  string  `json:"data_pagamento"`
	FormaPagamento string  `json:"forma_pagamento"`
	Observacao     string  `json:"observacao"`
}

type CriarPagamentoProcessoRequest struct {
	Valor          float64 `json:"valor"`
	DataPagamento  string  `json:"data_pagamento"`
	FormaPagamento string  `json:"forma_pagamento"`
	Observacao     string  `json:"observacao"`
}