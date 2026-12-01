package tarefas

import "time"

type FinanceiroTarefa struct {
	ID             uint64    `json:"id"`
	TarefaID       uint64    `json:"tarefa_id"`
	ValorPlanejado float64   `json:"valor_planejado"`
	ValorGasto     float64   `json:"valor_gasto"`
	ValorReservado float64   `json:"valor_reservado"`
	ValorSaido     float64   `json:"valor_saido"`
	Saldo          float64   `json:"saldo"`
	Disponivel     float64   `json:"disponivel"`
	Moeda          string    `json:"moeda"`
	Observacao     string    `json:"observacao"`
	CriadoEm       time.Time `json:"criado_em"`
	AtualizadoEm   time.Time `json:"atualizado_em"`
}

type TarefaListItem struct {
	ID           uint64     `json:"id"`
	ProcessoID   uint64     `json:"processo_id"`
	Nome         string     `json:"nome"`
	Descricao    string     `json:"descricao"`
	Status       string     `json:"status"`
	Prioridade   string     `json:"prioridade"`
	Prazo        *time.Time  `json:"prazo"`
	ConcluidaEm *time.Time  `json:"concluida_em"`
	Ordem        int        `json:"ordem"`
	CriadoEm    time.Time  `json:"criado_em"`
	AtualizadoEm time.Time  `json:"atualizado_em"`
}

type ContaFinanceiraTarefa struct {
	ID                 uint64                     `json:"id"`
	TarefaID           uint64                     `json:"tarefa_id"`
	Tipo               string                     `json:"tipo"`
	Nome               string                     `json:"nome"`
	Descricao          string                     `json:"descricao"`
	Pessoa             string                     `json:"pessoa"`
	DataEmissao        *string                    `json:"data_emissao"`
	DataVencimento     *string                    `json:"data_vencimento"`
	ValorTotal         float64                    `json:"valor_total"`
	QuantidadeParcelas int                        `json:"quantidade_parcelas"`
	TotalPago          float64                    `json:"total_pago"`
	TotalPendente      float64                    `json:"total_pendente"`
	Status             string                     `json:"status"`
	Observacao         string                     `json:"observacao"`
	CriadoEm           time.Time                  `json:"criado_em"`
	AtualizadoEm       time.Time                  `json:"atualizado_em"`
	Parcelas           []ParcelaFinanceiraTarefa  `json:"parcelas,omitempty"`
}

type ParcelaFinanceiraTarefa struct {
	ID             uint64    `json:"id"`
	ContaID        uint64    `json:"conta_id"`
	NumeroParcela  int       `json:"numero_parcela"`
	Valor          float64   `json:"valor"`
	ValorPago      float64   `json:"valor_pago"`
	ValorPendente  float64   `json:"valor_pendente"`
	DataVencimento string    `json:"data_vencimento"`
	DataPagamento  *string   `json:"data_pagamento"`
	Status         string    `json:"status"`
	Observacao     string    `json:"observacao"`
	CriadoEm       time.Time `json:"criado_em"`
	AtualizadoEm   time.Time `json:"atualizado_em"`
}

type PagamentoFinanceiroTarefa struct {
	ID             uint64    `json:"id"`
	ParcelaID      uint64    `json:"parcela_id"`
	Valor          float64   `json:"valor"`
	DataPagamento  string    `json:"data_pagamento"`
	FormaPagamento string    `json:"forma_pagamento"`
	Observacao     string    `json:"observacao"`
	CriadoEm       time.Time `json:"criado_em"`
}

type CriarContaTarefaRequest struct {
	Tipo               string  `json:"tipo"`
	Nome               string  `json:"nome"`
	Descricao          string  `json:"descricao"`
	Pessoa             string  `json:"pessoa"`
	DataEmissao        *string `json:"data_emissao"`
	DataVencimento     *string `json:"data_vencimento"`
	ValorTotal         float64 `json:"valor_total"`
	QuantidadeParcelas int     `json:"quantidade_parcelas"`
	Observacao         string  `json:"observacao"`
}

type AtualizarFinanceiroTarefaRequest struct {
	ValorPlanejado float64 `json:"valor_planejado"`
	Observacao     string  `json:"observacao"`
}

type CriarParcelaTarefaRequest struct {
	NumeroParcela  int     `json:"numero_parcela"`
	Valor          float64 `json:"valor"`
	DataVencimento string  `json:"data_vencimento"`
	Observacao     string  `json:"observacao"`
}

type RegistrarPagamentoTarefaRequest struct {
	Valor          float64 `json:"valor"`
	DataPagamento  string  `json:"data_pagamento"`
	FormaPagamento string  `json:"forma_pagamento"`
	Observacao     string  `json:"observacao"`
}

type ResumoFinanceiroTarefa struct {
	TarefaID       uint64  `json:"tarefa_id"`
	TarefaNome     string  `json:"tarefa_nome"`
	ValorPlanejado float64 `json:"valor_planejado"`
	ValorGasto     float64 `json:"valor_gasto"`
	ValorReservado float64 `json:"valor_reservado"`
	ValorSaido     float64 `json:"valor_saido"`
	Saldo          float64 `json:"saldo"`
	Disponivel     float64 `json:"disponivel"`
	Moeda          string  `json:"moeda"`
	Observacao     string  `json:"observacao"`
}