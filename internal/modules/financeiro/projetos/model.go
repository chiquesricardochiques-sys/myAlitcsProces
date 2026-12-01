package projetos

import "time"

type Conta struct {
	ID                 uint64    `json:"id"`
	ProjetoID          uint64    `json:"projeto_id"`
	ProcessoID         *uint64   `json:"processo_id"`
	TarefaID           *uint64   `json:"tarefa_id"`
	Tipo               string    `json:"tipo"`
	Descricao          string    `json:"descricao"`
	PessoaNome         string    `json:"pessoa_nome"`
	Documento          string    `json:"documento"`
	ValorTotal         float64   `json:"valor_total"`
	QuantidadeParcelas int       `json:"quantidade_parcelas"`
	TotalPago          float64   `json:"total_pago"`
	TotalPendente      float64   `json:"total_pendente"`
	DataEmissao        *string   `json:"data_emissao"`
	Status             string    `json:"status"`
	Observacao         string    `json:"observacao"`
	CriadoEm           time.Time `json:"criado_em"`
	AtualizadoEm       time.Time `json:"atualizado_em"`
}

type Parcela struct {
	ID             uint64    `json:"id"`
	ContaID        uint64    `json:"conta_id"`
	NumeroParcela  int       `json:"numero_parcela"`
	Valor          float64   `json:"valor"`
	ValorPago      float64   `json:"valor_pago"`
	ValorPendente  float64   `json:"valor_pendente"`
	DataVencimento string    `json:"data_vencimento"`
	Status         string    `json:"status"`
	Observacao     string    `json:"observacao"`
	CriadoEm       time.Time `json:"criado_em"`
	AtualizadoEm   time.Time `json:"atualizado_em"`
}

type Pagamento struct {
	ID             uint64    `json:"id"`
	ParcelaID      uint64    `json:"parcela_id"`
	ValorPago      float64   `json:"valor_pago"`
	DataPagamento  string    `json:"data_pagamento"`
	FormaPagamento string    `json:"forma_pagamento"`
	Observacao     string    `json:"observacao"`
	CriadoEm       time.Time `json:"criado_em"`
}

type Movimentacao struct {
	ID              uint64    `json:"id"`
	ProjetoID       *uint64   `json:"projeto_id"`
	ContaID         *uint64   `json:"conta_id"`
	ParcelaID       *uint64   `json:"parcela_id"`
	PagamentoID     *uint64   `json:"pagamento_id"`
	Tipo            string    `json:"tipo"`
	Origem          string    `json:"origem"`
	Destino         string    `json:"destino"`
	Descricao       string    `json:"descricao"`
	Valor           float64   `json:"valor"`
	FormaPagamento  string    `json:"forma_pagamento"`
	DataMovimentacao string   `json:"data_movimentacao"`
	Observacao      string    `json:"observacao"`
	CriadoEm        time.Time `json:"criado_em"`
}

type ResumoFinanceiro struct {
	ProjetoID       uint64  `json:"projeto_id"`
	TotalPagar      float64 `json:"total_pagar"`
	TotalPago       float64 `json:"total_pago"`
	TotalAPagar     float64 `json:"total_a_pagar"`
	TotalReceber    float64 `json:"total_receber"`
	TotalRecebido   float64 `json:"total_recebido"`
	TotalAReceber   float64 `json:"total_a_receber"`
	TotalEntradas   float64 `json:"total_entradas"`
	TotalSaidas     float64 `json:"total_saidas"`
	SaldoMovimentado float64 `json:"saldo_movimentado"`
}

type CriarContaRequest struct {
	ProjetoID          uint64  `json:"projeto_id"`
	ProcessoID         *uint64 `json:"processo_id"`
	TarefaID           *uint64 `json:"tarefa_id"`
	Tipo               string  `json:"tipo"`
	Descricao          string  `json:"descricao"`
	PessoaNome         string  `json:"pessoa_nome"`
	Documento          string  `json:"documento"`
	ValorTotal         float64 `json:"valor_total"`
	QuantidadeParcelas int     `json:"quantidade_parcelas"`
	DataEmissao        *string `json:"data_emissao"`
	Observacao         string  `json:"observacao"`
}

type CriarParcelaRequest struct {
	NumeroParcela  int     `json:"numero_parcela"`
	Valor          float64 `json:"valor"`
	DataVencimento string  `json:"data_vencimento"`
	Observacao     string  `json:"observacao"`
}

type CriarPagamentoRequest struct {
	ValorPago      float64 `json:"valor_pago"`
	DataPagamento  string  `json:"data_pagamento"`
	FormaPagamento string  `json:"forma_pagamento"`
	Observacao     string  `json:"observacao"`
}

type FiltroContas struct {
	ProjetoID  uint64
	ProcessoID uint64
	TarefaID   uint64
}

type FiltroMovimentacoes struct {
	ProjetoID uint64
	Tipo      string
}

// =====================================================
// RESUMO FINANCEIRO POR PROCESSO
// =====================================================

type ResumoFinanceiroProcesso struct {
	ProcessoID       uint64  `json:"processo_id"`
	ProjetoID        uint64  `json:"projeto_id"`
	ProcessoNome     string  `json:"processo_nome"`
	ProjetoNome      string  `json:"projeto_nome"`

	TotalPagar       float64 `json:"total_pagar"`
	TotalPago        float64 `json:"total_pago"`
	TotalAPagar      float64 `json:"total_a_pagar"`

	TotalReceber     float64 `json:"total_receber"`
	TotalRecebido    float64 `json:"total_recebido"`
	TotalAReceber    float64 `json:"total_a_receber"`

	TotalEntradas    float64 `json:"total_entradas"`
	TotalSaidas      float64 `json:"total_saidas"`
	SaldoMovimentado float64 `json:"saldo_movimentado"`
}

type ResumoFinanceiroTarefa struct {
	TarefaID         uint64  `json:"tarefa_id"`
	ProcessoID       uint64  `json:"processo_id"`
	ProjetoID        uint64  `json:"projeto_id"`

	TotalPagar       float64 `json:"total_pagar"`
	TotalPago        float64 `json:"total_pago"`
	TotalAPagar      float64 `json:"total_a_pagar"`

	TotalReceber     float64 `json:"total_receber"`
	TotalRecebido    float64 `json:"total_recebido"`
	TotalAReceber    float64 `json:"total_a_receber"`

	TotalEntradas    float64 `json:"total_entradas"`
	TotalSaidas      float64 `json:"total_saidas"`
	SaldoMovimentado float64 `json:"saldo_movimentado"`
}