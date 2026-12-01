package dashboard

// =====================================================
// FILTRO
// =====================================================

type FiltroDashboard struct {
	ProjetoID      uint64 // 0 = todos os projetos
	Meses          int    // janela do fluxo mensal (1..24)
	DiasVencimento int    // janela dos próximos vencimentos
}

// =====================================================
// RESUMO GERAL
// =====================================================

type Resumo struct {
	// Contas a receber
	TotalReceber  float64 `json:"total_receber"`
	TotalRecebido float64 `json:"total_recebido"`
	TotalAReceber float64 `json:"total_a_receber"`

	// Contas a pagar
	TotalPagar  float64 `json:"total_pagar"`
	TotalPago   float64 `json:"total_pago"`
	TotalAPagar float64 `json:"total_a_pagar"`

	// Dinheiro que realmente se moveu (financeiro_movimentacoes)
	TotalEntradas float64 `json:"total_entradas"`
	TotalSaidas   float64 `json:"total_saidas"`
	SaldoCaixa    float64 `json:"saldo_caixa"`

	// A receber pendente menos a pagar pendente
	SaldoPrevisto float64 `json:"saldo_previsto"`

	// Parcelas vencidas e ainda não quitadas
	VencidoReceber     float64 `json:"vencido_receber"`
	VencidoPagar       float64 `json:"vencido_pagar"`
	QtdVencidasReceber int     `json:"qtd_vencidas_receber"`
	QtdVencidasPagar   int     `json:"qtd_vencidas_pagar"`

	// Parcelas que vencem nos próximos 7 dias
	Vence7dReceber float64 `json:"vence_7d_receber"`
	Vence7dPagar   float64 `json:"vence_7d_pagar"`

	ContasTotal   int `json:"contas_total"`
	ContasAbertas int `json:"contas_abertas"`
}

// =====================================================
// POR PROJETO
// =====================================================

type ProjetoResumo struct {
	ProjetoID     uint64  `json:"projeto_id"`
	ProjetoNome   string  `json:"projeto_nome"`
	TotalReceber  float64 `json:"total_receber"`
	TotalRecebido float64 `json:"total_recebido"`
	TotalAReceber float64 `json:"total_a_receber"`
	TotalPagar    float64 `json:"total_pagar"`
	TotalPago     float64 `json:"total_pago"`
	TotalAPagar   float64 `json:"total_a_pagar"`
	Saldo         float64 `json:"saldo"` // recebido - pago
}

// =====================================================
// FLUXO MENSAL
// =====================================================

type FluxoMes struct {
	Mes      string  `json:"mes"` // YYYY-MM
	Entradas float64 `json:"entradas"`
	Saidas   float64 `json:"saidas"`
	Saldo    float64 `json:"saldo"`
}

// =====================================================
// VENCIMENTOS
// =====================================================

type Vencimento struct {
	ParcelaID      uint64  `json:"parcela_id"`
	ContaID        uint64  `json:"conta_id"`
	NumeroParcela  int     `json:"numero_parcela"`
	Descricao      string  `json:"descricao"`
	PessoaNome     string  `json:"pessoa_nome"`
	Tipo           string  `json:"tipo"` // pagar | receber
	ProjetoID      uint64  `json:"projeto_id"`
	ProjetoNome    string  `json:"projeto_nome"`
	DataVencimento string  `json:"data_vencimento"`
	ValorPendente  float64 `json:"valor_pendente"`
	DiasParaVencer int     `json:"dias_para_vencer"` // negativo = atrasada
	Atrasada       bool    `json:"atrasada"`
}

// =====================================================
// ÚLTIMAS MOVIMENTAÇÕES
// =====================================================

type Movimentacao struct {
	ID               uint64  `json:"id"`
	ProjetoID        *uint64 `json:"projeto_id"`
	ProjetoNome      string  `json:"projeto_nome"`
	Tipo             string  `json:"tipo"` // entrada | saida
	Origem           string  `json:"origem"`
	Destino          string  `json:"destino"`
	Descricao        string  `json:"descricao"`
	Valor            float64 `json:"valor"`
	FormaPagamento   string  `json:"forma_pagamento"`
	DataMovimentacao string  `json:"data_movimentacao"`
}

// =====================================================
// RESPOSTA COMPLETA
// =====================================================

type Dashboard struct {
	GeradoEm  string `json:"gerado_em"`
	ProjetoID uint64 `json:"projeto_id"`

	Resumo               Resumo          `json:"resumo"`
	Projetos             []ProjetoResumo `json:"projetos"`
	FluxoMensal          []FluxoMes      `json:"fluxo_mensal"`
	Vencimentos          []Vencimento    `json:"vencimentos"`
	UltimasMovimentacoes []Movimentacao  `json:"ultimas_movimentacoes"`
}
