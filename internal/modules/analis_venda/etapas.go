package analisevenda

import (
	"database/sql"
	"strings"
)

// Cada etapa declara: tabela, colunas (na mesma ordem dos valores),
// como ler uma linha, quais valores gravar e as regras extras.

// ---------------------------------------------------------------------------
// Prospecção
// ---------------------------------------------------------------------------

func novaProspeccao(db *sql.DB) *recurso[Prospeccao, ProspeccaoInput] {
	return novoRecurso(db, "vendas_prospeccao",
		[]string{
			"cliente", "papel_contato", "telefone", "email", "segmento_porte",
			"motivo_compatibilidade", "gancho_abordagem", "canal_abordagem",
			"quantidade_tentativas", "resposta",
		},
		func(s scanner) (Prospeccao, error) {
			var x Prospeccao
			var tentativas sql.NullInt64

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.Cliente, &x.PapelContato, &x.Telefone,
				&x.Email, &x.SegmentoPorte, &x.MotivoCompatibilidade, &x.GanchoAbordagem,
				&x.CanalAbordagem, &tentativas, &x.Resposta, &x.CriadoEm, &x.AtualizadoEm,
			)
			x.QuantidadeTentativas = int(tentativas.Int64)

			return x, err
		},
		func(in *ProspeccaoInput) []any {
			return []any{
				in.Cliente, in.PapelContato, in.Telefone, in.Email, in.SegmentoPorte,
				in.MotivoCompatibilidade, in.GanchoAbordagem, in.CanalAbordagem,
				in.QuantidadeTentativas, in.Resposta,
			}
		},
		func(in *ProspeccaoInput) uint64 { return in.AnaliseVendaID },
		func(in *ProspeccaoInput) error {
			if in.QuantidadeTentativas != nil && *in.QuantidadeTentativas < 0 {
				return ErrDadosInvalidos
			}
			return nil
		},
		mensagens{
			"Prospecção criada com sucesso",
			"Prospecção atualizada com sucesso",
			"Prospecção excluída com sucesso",
		},
	)
}

// ---------------------------------------------------------------------------
// Qualificação
// ---------------------------------------------------------------------------

func novaQualificacao(db *sql.DB) *recurso[Qualificacao, QualificacaoInput] {
	return novoRecurso(db, "vendas_qualificacao",
		[]string{
			"data_hora_chegada", "data_hora_primeira_resposta", "necessidade_cliente",
			"atendimento_oferta", "dor_objetivo", "prazo_cliente", "decisor",
			"verba_compativel", "resultado",
		},
		func(s scanner) (Qualificacao, error) {
			var x Qualificacao

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.DataHoraChegada, &x.DataHoraPrimeiraResposta,
				&x.NecessidadeCliente, &x.AtendimentoOferta, &x.DorObjetivo, &x.PrazoCliente,
				&x.Decisor, &x.VerbaCompativel, &x.Resultado, &x.CriadoEm, &x.AtualizadoEm,
			)

			return x, err
		},
		func(in *QualificacaoInput) []any {
			return []any{
				in.DataHoraChegada, in.DataHoraPrimeiraResposta, in.NecessidadeCliente,
				in.AtendimentoOferta, in.DorObjetivo, in.PrazoCliente, in.Decisor,
				in.VerbaCompativel, in.Resultado,
			}
		},
		func(in *QualificacaoInput) uint64 { return in.AnaliseVendaID },
		nil,
		mensagens{
			"Qualificação criada com sucesso",
			"Qualificação atualizada com sucesso",
			"Qualificação excluída com sucesso",
		},
	)
}

// ---------------------------------------------------------------------------
// Proposta
// ---------------------------------------------------------------------------

func novaProposta(db *sql.DB) *recurso[Proposta, PropostaInput] {
	return novoRecurso(db, "vendas_propostas",
		[]string{
			"pedido_cliente", "itens_escopo", "tabela_preco", "margem_prevista",
			"valor_total", "condicoes_pagamento", "validade_proposta",
			"estoque_capacidade_conferidos", "data_acompanhamento",
		},
		func(s scanner) (Proposta, error) {
			var x Proposta

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.PedidoCliente, &x.ItensEscopo, &x.TabelaPreco,
				&x.MargemPrevista, &x.ValorTotal, &x.CondicoesPagamento, &x.ValidadeProposta,
				&x.EstoqueCapacidadeConferidos, &x.DataAcompanhamento, &x.CriadoEm, &x.AtualizadoEm,
			)

			return x, err
		},
		func(in *PropostaInput) []any {
			return []any{
				in.PedidoCliente, in.ItensEscopo, in.TabelaPreco, in.MargemPrevista,
				in.ValorTotal, in.CondicoesPagamento, in.ValidadeProposta,
				in.EstoqueCapacidadeConferidos, in.DataAcompanhamento,
			}
		},
		func(in *PropostaInput) uint64 { return in.AnaliseVendaID },
		func(in *PropostaInput) error {
			if in.ValorTotal != nil && *in.ValorTotal < 0 {
				return ErrDadosInvalidos
			}
			return nil
		},
		mensagens{
			"Proposta criada com sucesso",
			"Proposta atualizada com sucesso",
			"Proposta excluída com sucesso",
		},
	)
}

// ---------------------------------------------------------------------------
// Negociação
// ---------------------------------------------------------------------------

func novaNegociacao(db *sql.DB) *recurso[Negociacao, NegociacaoInput] {
	return novoRecurso(db, "vendas_negociacoes",
		[]string{
			"principal_objecao", "desconto_condicao_solicitada", "responsavel_aprovacao",
			"contrapartida", "termos_finais", "status", "motivo_perda",
		},
		func(s scanner) (Negociacao, error) {
			var x Negociacao

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.PrincipalObjecao, &x.DescontoCondicaoSolicitada,
				&x.ResponsavelAprovacao, &x.Contrapartida, &x.TermosFinais, &x.Status,
				&x.MotivoPerda, &x.CriadoEm, &x.AtualizadoEm,
			)

			return x, err
		},
		func(in *NegociacaoInput) []any {
			return []any{
				in.PrincipalObjecao, in.DescontoCondicaoSolicitada, in.ResponsavelAprovacao,
				in.Contrapartida, in.TermosFinais, in.Status, in.MotivoPerda,
			}
		},
		func(in *NegociacaoInput) uint64 { return in.AnaliseVendaID },
		nil,
		mensagens{
			"Negociação criada com sucesso",
			"Negociação atualizada com sucesso",
			"Negociação excluída com sucesso",
		},
	)
}

// ---------------------------------------------------------------------------
// Pedido
// ---------------------------------------------------------------------------

func novoPedido(db *sql.DB) *recurso[Pedido, PedidoInput] {
	return novoRecurso(db, "vendas_pedidos",
		[]string{
			"cliente_validado", "limite_credito_ok", "titulos_atrasados_ok",
			"margem_aprovada", "estoque_capacidade_ok", "dados_fiscais_completos",
			"valor_final", "prazo_entrega", "numero_pedido_erp",
		},
		func(s scanner) (Pedido, error) {
			var x Pedido

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.ClienteValidado, &x.LimiteCreditoOK,
				&x.TitulosAtrasadosOK, &x.MargemAprovada, &x.EstoqueCapacidadeOK,
				&x.DadosFiscaisCompletos, &x.ValorFinal, &x.PrazoEntrega,
				&x.NumeroPedidoERP, &x.CriadoEm, &x.AtualizadoEm,
			)

			return x, err
		},
		func(in *PedidoInput) []any {
			return []any{
				in.ClienteValidado, in.LimiteCreditoOK, in.TitulosAtrasadosOK,
				in.MargemAprovada, in.EstoqueCapacidadeOK, in.DadosFiscaisCompletos,
				in.ValorFinal, in.PrazoEntrega, in.NumeroPedidoERP,
			}
		},
		func(in *PedidoInput) uint64 { return in.AnaliseVendaID },
		func(in *PedidoInput) error {
			if in.ValorFinal != nil && *in.ValorFinal < 0 {
				return ErrDadosInvalidos
			}
			return nil
		},
		mensagens{
			"Pedido criado com sucesso",
			"Pedido atualizado com sucesso",
			"Pedido excluído com sucesso",
		},
	)
}

// ---------------------------------------------------------------------------
// Pós-venda
// ---------------------------------------------------------------------------

func novoPosVenda(db *sql.DB) *recurso[PosVenda, PosVendaInput] {
	return novoRecurso(db, "vendas_pos_venda",
		[]string{
			"inicio_entrega", "status_implantacao", "feedback_cliente", "risco_churn",
			"vencimento_contrato", "proxima_oportunidade", "quantidade_indicacoes",
		},
		func(s scanner) (PosVenda, error) {
			var x PosVenda
			var indicacoes sql.NullInt64

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.InicioEntrega, &x.StatusImplantacao,
				&x.FeedbackCliente, &x.RiscoChurn, &x.VencimentoContrato,
				&x.ProximaOportunidade, &indicacoes, &x.CriadoEm, &x.AtualizadoEm,
			)
			x.QuantidadeIndicacoes = int(indicacoes.Int64)

			return x, err
		},
		func(in *PosVendaInput) []any {
			return []any{
				in.InicioEntrega, in.StatusImplantacao, in.FeedbackCliente, in.RiscoChurn,
				in.VencimentoContrato, in.ProximaOportunidade, in.QuantidadeIndicacoes,
			}
		},
		func(in *PosVendaInput) uint64 { return in.AnaliseVendaID },
		func(in *PosVendaInput) error {
			if in.QuantidadeIndicacoes != nil && *in.QuantidadeIndicacoes < 0 {
				return ErrDadosInvalidos
			}
			return nil
		},
		mensagens{
			"Pós-venda criado com sucesso",
			"Pós-venda atualizado com sucesso",
			"Pós-venda excluído com sucesso",
		},
	)
}

// ---------------------------------------------------------------------------
// Fechamento
// ---------------------------------------------------------------------------

var resultadosValidos = map[string]bool{
	"em_andamento": true,
	"ganho":        true,
	"perdido":      true,
	"cancelado":    true,
}

var etapasValidas = map[string]bool{
	"prospeccao":   true,
	"qualificacao": true,
	"proposta":     true,
	"negociacao":   true,
	"pedido":       true,
	"pos_venda":    true,
}

func validarFechamento(in *FechamentoInput) error {
	if in.Resultado != nil {
		*in.Resultado = strings.ToLower(strings.TrimSpace(*in.Resultado))

		if !resultadosValidos[*in.Resultado] {
			return ErrDadosInvalidos
		}
	}

	if in.EtapaFinal != nil {
		*in.EtapaFinal = strings.ToLower(strings.TrimSpace(*in.EtapaFinal))

		if *in.EtapaFinal != "" && !etapasValidas[*in.EtapaFinal] {
			return ErrDadosInvalidos
		}
	}

	if in.ValorFechado != nil && *in.ValorFechado < 0 {
		return ErrDadosInvalidos
	}

	return nil
}

func novoFechamento(db *sql.DB) *recurso[Fechamento, FechamentoInput] {
	return novoRecurso(db, "vendas_fechamentos",
		[]string{
			"resultado", "data_fechamento", "valor_fechado", "etapa_final",
			"motivo", "aprendizado", "proximo_passo",
		},
		func(s scanner) (Fechamento, error) {
			var x Fechamento

			err := s.Scan(
				&x.ID, &x.AnaliseVendaID, &x.Resultado, &x.DataFechamento, &x.ValorFechado,
				&x.EtapaFinal, &x.Motivo, &x.Aprendizado, &x.ProximoPasso,
				&x.CriadoEm, &x.AtualizadoEm,
			)

			return x, err
		},
		func(in *FechamentoInput) []any {
			return []any{
				in.Resultado, in.DataFechamento, in.ValorFechado, in.EtapaFinal,
				in.Motivo, in.Aprendizado, in.ProximoPasso,
			}
		},
		func(in *FechamentoInput) uint64 { return in.AnaliseVendaID },
		validarFechamento,
		mensagens{
			"Fechamento registrado com sucesso",
			"Fechamento atualizado com sucesso",
			"Fechamento excluído com sucesso",
		},
	)
}