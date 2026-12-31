package analisevenda

import "time"

// ---------------------------------------------------------------------------
// Projetos e análises
// ---------------------------------------------------------------------------

type Projeto struct {
	ID           int64     `json:"id"`
	Nome         string    `json:"nome"`
	Descricao    string    `json:"descricao"`
	Status       string    `json:"status"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

type AnaliseVenda struct {
	ID           int64     `json:"id"`
	ProjetoID    int64     `json:"projeto_id"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

// ---------------------------------------------------------------------------
// Prospecção
// ---------------------------------------------------------------------------

type Prospeccao struct {
	ID                    uint64    `json:"id"`
	AnaliseVendaID        uint64    `json:"analise_venda_id"`
	Cliente               *string   `json:"cliente"`
	PapelContato          *string   `json:"papel_contato"`
	Telefone              *string   `json:"telefone"`
	Email                 *string   `json:"email"`
	SegmentoPorte         *string   `json:"segmento_porte"`
	MotivoCompatibilidade *string   `json:"motivo_compatibilidade"`
	GanchoAbordagem       *string   `json:"gancho_abordagem"`
	CanalAbordagem        *string   `json:"canal_abordagem"`
	QuantidadeTentativas  int       `json:"quantidade_tentativas"`
	Resposta              *string   `json:"resposta"`
	CriadoEm              time.Time `json:"criado_em"`
	AtualizadoEm          time.Time `json:"atualizado_em"`
}

type ProspeccaoInput struct {
	AnaliseVendaID        uint64  `json:"analise_venda_id"`
	Cliente               *string `json:"cliente"`
	PapelContato          *string `json:"papel_contato"`
	Telefone              *string `json:"telefone"`
	Email                 *string `json:"email"`
	SegmentoPorte         *string `json:"segmento_porte"`
	MotivoCompatibilidade *string `json:"motivo_compatibilidade"`
	GanchoAbordagem       *string `json:"gancho_abordagem"`
	CanalAbordagem        *string `json:"canal_abordagem"`
	QuantidadeTentativas  *int    `json:"quantidade_tentativas"`
	Resposta              *string `json:"resposta"`
}

// ---------------------------------------------------------------------------
// Qualificação
// ---------------------------------------------------------------------------

type Qualificacao struct {
	ID                       uint64     `json:"id"`
	AnaliseVendaID           uint64     `json:"analise_venda_id"`
	DataHoraChegada          *time.Time `json:"data_hora_chegada"`
	DataHoraPrimeiraResposta *time.Time `json:"data_hora_primeira_resposta"`
	NecessidadeCliente       *string    `json:"necessidade_cliente"`
	AtendimentoOferta        *string    `json:"atendimento_oferta"`
	DorObjetivo              *string    `json:"dor_objetivo"`
	PrazoCliente             *time.Time `json:"prazo_cliente"`
	Decisor                  *string    `json:"decisor"`
	VerbaCompativel          *string    `json:"verba_compativel"`
	Resultado                *string    `json:"resultado"`
	CriadoEm                 time.Time  `json:"criado_em"`
	AtualizadoEm             time.Time  `json:"atualizado_em"`
}

type QualificacaoInput struct {
	AnaliseVendaID           uint64     `json:"analise_venda_id"`
	DataHoraChegada          *time.Time `json:"data_hora_chegada"`
	DataHoraPrimeiraResposta *time.Time `json:"data_hora_primeira_resposta"`
	NecessidadeCliente       *string    `json:"necessidade_cliente"`
	AtendimentoOferta        *string    `json:"atendimento_oferta"`
	DorObjetivo              *string    `json:"dor_objetivo"`
	PrazoCliente             *time.Time `json:"prazo_cliente"`
	Decisor                  *string    `json:"decisor"`
	VerbaCompativel          *string    `json:"verba_compativel"`
	Resultado                *string    `json:"resultado"`
}

// ---------------------------------------------------------------------------
// Proposta
// ---------------------------------------------------------------------------

type Proposta struct {
	ID                          uint64     `json:"id"`
	AnaliseVendaID              uint64     `json:"analise_venda_id"`
	PedidoCliente               *string    `json:"pedido_cliente"`
	ItensEscopo                 *string    `json:"itens_escopo"`
	TabelaPreco                 *string    `json:"tabela_preco"`
	MargemPrevista              *float64   `json:"margem_prevista"`
	ValorTotal                  *float64   `json:"valor_total"`
	CondicoesPagamento          *string    `json:"condicoes_pagamento"`
	ValidadeProposta            *time.Time `json:"validade_proposta"`
	EstoqueCapacidadeConferidos *bool      `json:"estoque_capacidade_conferidos"`
	DataAcompanhamento          *time.Time `json:"data_acompanhamento"`
	CriadoEm                    time.Time  `json:"criado_em"`
	AtualizadoEm                time.Time  `json:"atualizado_em"`
}

type PropostaInput struct {
	AnaliseVendaID              uint64     `json:"analise_venda_id"`
	PedidoCliente               *string    `json:"pedido_cliente"`
	ItensEscopo                 *string    `json:"itens_escopo"`
	TabelaPreco                 *string    `json:"tabela_preco"`
	MargemPrevista              *float64   `json:"margem_prevista"`
	ValorTotal                  *float64   `json:"valor_total"`
	CondicoesPagamento          *string    `json:"condicoes_pagamento"`
	ValidadeProposta            *time.Time `json:"validade_proposta"`
	EstoqueCapacidadeConferidos *bool      `json:"estoque_capacidade_conferidos"`
	DataAcompanhamento          *time.Time `json:"data_acompanhamento"`
}

// ---------------------------------------------------------------------------
// Negociação
// ---------------------------------------------------------------------------

type Negociacao struct {
	ID                         uint64    `json:"id"`
	AnaliseVendaID             uint64    `json:"analise_venda_id"`
	PrincipalObjecao           *string   `json:"principal_objecao"`
	DescontoCondicaoSolicitada *string   `json:"desconto_condicao_solicitada"`
	ResponsavelAprovacao       *string   `json:"responsavel_aprovacao"`
	Contrapartida              *string   `json:"contrapartida"`
	TermosFinais               *string   `json:"termos_finais"`
	Status                     *string   `json:"status"`
	MotivoPerda                *string   `json:"motivo_perda"`
	CriadoEm                   time.Time `json:"criado_em"`
	AtualizadoEm               time.Time `json:"atualizado_em"`
}

type NegociacaoInput struct {
	AnaliseVendaID             uint64  `json:"analise_venda_id"`
	PrincipalObjecao           *string `json:"principal_objecao"`
	DescontoCondicaoSolicitada *string `json:"desconto_condicao_solicitada"`
	ResponsavelAprovacao       *string `json:"responsavel_aprovacao"`
	Contrapartida              *string `json:"contrapartida"`
	TermosFinais               *string `json:"termos_finais"`
	Status                     *string `json:"status"`
	MotivoPerda                *string `json:"motivo_perda"`
}

// ---------------------------------------------------------------------------
// Pedido
// ---------------------------------------------------------------------------

type Pedido struct {
	ID                    uint64     `json:"id"`
	AnaliseVendaID        uint64     `json:"analise_venda_id"`
	ClienteValidado       *bool      `json:"cliente_validado"`
	LimiteCreditoOK       *bool      `json:"limite_credito_ok"`
	TitulosAtrasadosOK    *bool      `json:"titulos_atrasados_ok"`
	MargemAprovada        *bool      `json:"margem_aprovada"`
	EstoqueCapacidadeOK   *bool      `json:"estoque_capacidade_ok"`
	DadosFiscaisCompletos *bool      `json:"dados_fiscais_completos"`
	ValorFinal            *float64   `json:"valor_final"`
	PrazoEntrega          *time.Time `json:"prazo_entrega"`
	NumeroPedidoERP       *string    `json:"numero_pedido_erp"`
	CriadoEm              time.Time  `json:"criado_em"`
	AtualizadoEm          time.Time  `json:"atualizado_em"`
}

type PedidoInput struct {
	AnaliseVendaID        uint64     `json:"analise_venda_id"`
	ClienteValidado       *bool      `json:"cliente_validado"`
	LimiteCreditoOK       *bool      `json:"limite_credito_ok"`
	TitulosAtrasadosOK    *bool      `json:"titulos_atrasados_ok"`
	MargemAprovada        *bool      `json:"margem_aprovada"`
	EstoqueCapacidadeOK   *bool      `json:"estoque_capacidade_ok"`
	DadosFiscaisCompletos *bool      `json:"dados_fiscais_completos"`
	ValorFinal            *float64   `json:"valor_final"`
	PrazoEntrega          *time.Time `json:"prazo_entrega"`
	NumeroPedidoERP       *string    `json:"numero_pedido_erp"`
}

// ---------------------------------------------------------------------------
// Pós-venda
// ---------------------------------------------------------------------------

type PosVenda struct {
	ID                   uint64     `json:"id"`
	AnaliseVendaID       uint64     `json:"analise_venda_id"`
	InicioEntrega        *time.Time `json:"inicio_entrega"`
	StatusImplantacao    *string    `json:"status_implantacao"`
	FeedbackCliente      *string    `json:"feedback_cliente"`
	RiscoChurn           *string    `json:"risco_churn"`
	VencimentoContrato   *time.Time `json:"vencimento_contrato"`
	ProximaOportunidade  *string    `json:"proxima_oportunidade"`
	QuantidadeIndicacoes int        `json:"quantidade_indicacoes"`
	CriadoEm             time.Time  `json:"criado_em"`
	AtualizadoEm         time.Time  `json:"atualizado_em"`
}

type PosVendaInput struct {
	AnaliseVendaID       uint64     `json:"analise_venda_id"`
	InicioEntrega        *time.Time `json:"inicio_entrega"`
	StatusImplantacao    *string    `json:"status_implantacao"`
	FeedbackCliente      *string    `json:"feedback_cliente"`
	RiscoChurn           *string    `json:"risco_churn"`
	VencimentoContrato   *time.Time `json:"vencimento_contrato"`
	ProximaOportunidade  *string    `json:"proxima_oportunidade"`
	QuantidadeIndicacoes *int       `json:"quantidade_indicacoes"`
}

// ---------------------------------------------------------------------------
// Fechamento (resultado final da análise)
// ---------------------------------------------------------------------------

type Fechamento struct {
	ID             uint64     `json:"id"`
	AnaliseVendaID uint64     `json:"analise_venda_id"`
	Resultado      string     `json:"resultado"`
	DataFechamento *time.Time `json:"data_fechamento"`
	ValorFechado   *float64   `json:"valor_fechado"`
	EtapaFinal     *string    `json:"etapa_final"`
	Motivo         *string    `json:"motivo"`
	Aprendizado    *string    `json:"aprendizado"`
	ProximoPasso   *string    `json:"proximo_passo"`
	CriadoEm       time.Time  `json:"criado_em"`
	AtualizadoEm   time.Time  `json:"atualizado_em"`
}

type FechamentoInput struct {
	AnaliseVendaID uint64     `json:"analise_venda_id"`
	Resultado      *string    `json:"resultado"`
	DataFechamento *time.Time `json:"data_fechamento"`
	ValorFechado   *float64   `json:"valor_fechado"`
	EtapaFinal     *string    `json:"etapa_final"`
	Motivo         *string    `json:"motivo"`
	Aprendizado    *string    `json:"aprendizado"`
	ProximoPasso   *string    `json:"proximo_passo"`
}