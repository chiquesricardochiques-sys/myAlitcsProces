package processos

import (
	"database/sql"
)

type ProcessosFinanceiroRepository struct {
	DB *sql.DB
}

func NewProcessosFinanceiroRepository(db *sql.DB) *ProcessosFinanceiroRepository {
	return &ProcessosFinanceiroRepository{DB: db}
}

// =========================================================
// FINANCEIRO
// =========================================================

func (r *ProcessosFinanceiroRepository) BuscarFinanceiro(processoID int64) (*FinanceiroProcesso, error) {
	var f FinanceiroProcesso

	err := r.DB.QueryRow(`
		SELECT
			p.projeto_id,
			p.id,
			pr.nome,
			p.nome,
			COALESCE(fp.valor_planejado, 0),
			COALESCE(fp.valor_gasto, 0),
			COALESCE(fp.valor_reservado, 0),
			COALESCE(fp.observacao, '')
		FROM processos p
		INNER JOIN projetos pr ON pr.id = p.projeto_id
		LEFT JOIN financeiro_processos fp ON fp.processo_id = p.id
		WHERE p.id = ?
	`, processoID).Scan(
		&f.ProjetoID,
		&f.ProcessoID,
		&f.ProjetoNome,
		&f.ProcessoNome,
		&f.ValorPlanejado,
		&f.ValorGasto,
		&f.ValorReservado,
		&f.Observacao,
	)

	if err != nil {
		return nil, err
	}

	f.ValorSaido = f.ValorGasto
	f.Saldo = f.ValorPlanejado - f.ValorGasto
	f.Disponivel = f.ValorPlanejado - f.ValorGasto - f.ValorReservado
	f.Moeda = "BRL"

	return &f, nil
}

func (r *ProcessosFinanceiroRepository) AtualizarFinanceiro(
	processoID int64,
	req AtualizarFinanceiroProcessoRequest,
) error {
	_, err := r.DB.Exec(`
		INSERT INTO financeiro_processos (
			projeto_id,
			processo_id,
			valor_planejado,
			valor_gasto,
			valor_reservado,
			observacao
		 )
		SELECT
			projeto_id,
			id,
			?,
			0,
			0,
			?
		FROM processos
		WHERE id = ?
		ON DUPLICATE KEY UPDATE
			valor_planejado = VALUES(valor_planejado),
			observacao = VALUES(observacao)
	`,
		req.ValorPlanejado,
		req.Observacao,
		processoID,
	)

	return err
}

// =========================================================
// CONTAS
// =========================================================

func (r *ProcessosFinanceiroRepository) ListarContas(processoID int64) ([]ContaProcesso, error) {
	rows, err := r.DB.Query(`
		SELECT
			id,
			processo_id,
			tipo,
			descricao,
			COALESCE(pessoa_nome, ''),
			COALESCE(documento, ''),
			valor_total,
			quantidade_parcelas,
			data_emissao,
			COALESCE(observacao, ''),
			status,
			total_pago,
			total_pendente
		FROM processos_contas_header
		WHERE processo_id = ?
		ORDER BY id DESC
	`, processoID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	contas := []ContaProcesso{}

	for rows.Next() {
		var c ContaProcesso

		err := rows.Scan(
			&c.ID,
			&c.ProcessoID,
			&c.Tipo,
			&c.Descricao,
			&c.PessoaNome,
			&c.Documento,
			&c.ValorTotal,
			&c.QuantidadeParcelas,
			&c.DataEmissao,
			&c.Observacao,
			&c.Status,
			&c.TotalPago,
			&c.TotalPendente,
		)

		if err != nil {
			return nil, err
		}

		contas = append(contas, c)
	}

	return contas, rows.Err()
}

func (r *ProcessosFinanceiroRepository) CriarConta(
	processoID int64,
	req CriarContaProcessoRequest,
) (int64, error) {
	result, err := r.DB.Exec(`
		INSERT INTO processos_contas_header (
			processo_id,
			tipo,
			descricao,
			pessoa_nome,
			documento,
			valor_total,
			quantidade_parcelas,
			data_emissao,
			observacao,
			status,
			total_pago,
			total_pendente
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'pendente', 0, ?)
	`,
		processoID,
		req.Tipo,
		req.Descricao,
		req.PessoaNome,
		req.Documento,
		req.ValorTotal,
		req.QuantidadeParcelas,
		req.DataEmissao,
		req.Observacao,
		req.ValorTotal,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *ProcessosFinanceiroRepository) BuscarConta(id int64) (*ContaProcesso, error) {
	var c ContaProcesso

	err := r.DB.QueryRow(`
		SELECT
			id,
			processo_id,
			tipo,
			descricao,
			COALESCE(pessoa_nome, ''),
			COALESCE(documento, ''),
			valor_total,
			quantidade_parcelas,
			data_emissao,
			COALESCE(observacao, ''),
			status,
			total_pago,
			total_pendente
		FROM processos_contas_header
		WHERE id = ?
	`, id).Scan(
		&c.ID,
		&c.ProcessoID,
		&c.Tipo,
		&c.Descricao,
		&c.PessoaNome,
		&c.Documento,
		&c.ValorTotal,
		&c.QuantidadeParcelas,
		&c.DataEmissao,
		&c.Observacao,
		&c.Status,
		&c.TotalPago,
		&c.TotalPendente,
	)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *ProcessosFinanceiroRepository) ExcluirConta(id int64) error {
	_, err := r.DB.Exec(`
		DELETE FROM processos_contas_header
		WHERE id = ?
	`, id)

	return err
}

// =========================================================
// PARCELAS
// =========================================================

func (r *ProcessosFinanceiroRepository) ListarParcelas(contaID int64) ([]ParcelaProcesso, error) {
	rows, err := r.DB.Query(`
		SELECT
			id,
			conta_id,
			numero_parcela,
			valor_parcela,
			valor_pago,
			valor_pendente,
			data_vencimento,
			status,
			COALESCE(observacao, '')
		FROM processos_contas_body
		WHERE conta_id = ?
		ORDER BY numero_parcela
	`, contaID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parcelas := []ParcelaProcesso{}

	for rows.Next() {
		var p ParcelaProcesso

		err := rows.Scan(
			&p.ID,
			&p.ContaID,
			&p.NumeroParcela,
			&p.ValorParcela,
			&p.ValorPago,
			&p.ValorPendente,
			&p.DataVencimento,
			&p.Status,
			&p.Observacao,
		)

		if err != nil {
			return nil, err
		}

		parcelas = append(parcelas, p)
	}

	return parcelas, rows.Err()
}

func (r *ProcessosFinanceiroRepository) CriarParcela(
	contaID int64,
	req CriarParcelaProcessoRequest,
) (int64, error) {
	result, err := r.DB.Exec(`
		INSERT INTO processos_contas_body (
			conta_id,
			numero_parcela,
			valor_parcela,
			valor_pago,
			valor_pendente,
			data_vencimento,
			status,
			observacao
		 )
		VALUES (?, ?, ?, 0, ?, ?, 'pendente', ?)
	`,
		contaID,
		req.NumeroParcela,
		req.ValorParcela,
		req.ValorParcela,
		req.DataVencimento,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

// =========================================================
// PAGAMENTOS
// =========================================================

func (r *ProcessosFinanceiroRepository) CriarPagamento(
	parcelaID int64,
	req CriarPagamentoProcessoRequest,
) (int64, error) {
	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Bloqueia a parcela durante o pagamento.
	var contaID int64
	var valorParcela float64
	var valorPagoAtual float64

	err = tx.QueryRow(`
		SELECT conta_id, valor_parcela, valor_pago
		FROM processos_contas_body
		WHERE id = ?
		FOR UPDATE
	`, parcelaID).Scan(&contaID, &valorParcela, &valorPagoAtual)

	if err != nil {
		return 0, err
	}

	if req.Valor <= 0 || req.Valor > valorParcela-valorPagoAtual {
		return 0, sql.ErrNoRows
	}

	result, err := tx.Exec(`
		INSERT INTO processos_contas_pagamentos (
			parcela_id,
			valor,
			data_pagamento,
			forma_pagamento,
			observacao
		 )
		VALUES (?, ?, ?, ?, ?)
	`,
		parcelaID,
		req.Valor,
		req.DataPagamento,
		req.FormaPagamento,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	novoPago := valorPagoAtual + req.Valor
	novoPendente := valorParcela - novoPago

	statusParcela := "parcial"
	if novoPendente <= 0 {
		statusParcela = "pago"
	}

	_, err = tx.Exec(`
		UPDATE processos_contas_body
		SET
			valor_pago = ?,
			valor_pendente = ?,
			status = ?
		WHERE id = ?
	`,
		novoPago,
		novoPendente,
		statusParcela,
		parcelaID,
	)

	if err != nil {
		return 0, err
	}

	// Recalcula os totais da conta.
	_, err = tx.Exec(`
		UPDATE processos_contas_header h
		SET
			total_pago = (
				SELECT COALESCE(SUM(valor_pago), 0)
				FROM processos_contas_body
				WHERE conta_id = h.id
			),
			total_pendente = (
				SELECT COALESCE(SUM(valor_pendente), 0)
				FROM processos_contas_body
				WHERE conta_id = h.id
			),
			status = CASE
				WHEN (
					SELECT COALESCE(SUM(valor_pendente), 0)
					FROM processos_contas_body
					WHERE conta_id = h.id
				) <= 0 THEN 'pago'
				WHEN (
					SELECT COALESCE(SUM(valor_pago), 0)
					FROM processos_contas_body
					WHERE conta_id = h.id
				) > 0 THEN 'parcial'
				ELSE 'pendente'
			END
		WHERE h.id = ?
	`, contaID)

	if err != nil {
		return 0, err
	}

	pagamentoID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return pagamentoID, nil
}