package tarefas

import (
	"context"
	"database/sql"
	"errors"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) GarantirFinanceiro(ctx context.Context, tarefaID uint64) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT IGNORE INTO financeiro_tarefas (tarefa_id)
		VALUES (?)
	`, tarefaID)

	return err
}

func (r *Repository) TarefaExiste(ctx context.Context, tarefaID uint64) (bool, error) {
	var existe bool

	err := r.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM tarefas WHERE id = ?
		)
	`, tarefaID).Scan(&existe)

	return existe, err
}

func (r *Repository) BuscarFinanceiro(ctx context.Context, tarefaID uint64) (*FinanceiroTarefa, error) {
	if err := r.GarantirFinanceiro(ctx, tarefaID); err != nil {
		return nil, err
	}

	financeiro := &FinanceiroTarefa{}

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			id,
			tarefa_id,
			valor_planejado,
			valor_gasto,
			valor_reservado,
			valor_saido,
			saldo,
			disponivel,
			moeda,
			COALESCE(observacao, ''),
			criado_em,
			atualizado_em
		FROM financeiro_tarefas
		WHERE tarefa_id = ?
	`, tarefaID).Scan(
		&financeiro.ID,
		&financeiro.TarefaID,
		&financeiro.ValorPlanejado,
		&financeiro.ValorGasto,
		&financeiro.ValorReservado,
		&financeiro.ValorSaido,
		&financeiro.Saldo,
		&financeiro.Disponivel,
		&financeiro.Moeda,
		&financeiro.Observacao,
		&financeiro.CriadoEm,
		&financeiro.AtualizadoEm,
	)

	if err != nil {
		return nil, err
	}

	return financeiro, nil
}

func (r *Repository) AtualizarFinanceiro(
	ctx context.Context,
	tarefaID uint64,
	req AtualizarFinanceiroTarefaRequest,
) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE financeiro_tarefas
		SET
			valor_planejado = ?,
			observacao = ?,
			saldo = ? - valor_gasto,
			disponivel = ? - valor_gasto - valor_reservado
		WHERE tarefa_id = ?
	`,
		req.ValorPlanejado,
		req.Observacao,
		req.ValorPlanejado,
		req.ValorPlanejado,
		tarefaID,
	)

	return err
}

func (r *Repository) RecalcularFinanceiro(ctx context.Context, tarefaID uint64) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE financeiro_tarefas f
		SET
			f.valor_gasto = (
				SELECT COALESCE(SUM(c.total_pago), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.valor_reservado = (
				SELECT COALESCE(SUM(c.total_pendente), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.valor_saido = (
				SELECT COALESCE(SUM(c.total_pago), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.saldo = f.valor_planejado - (
				SELECT COALESCE(SUM(c.total_pago), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.disponivel = f.valor_planejado
				- (
					SELECT COALESCE(SUM(c.total_pago), 0)
					FROM financeiro_tarefas_contas c
					WHERE c.tarefa_id = f.tarefa_id
					  AND c.tipo = 'pagar'
				)
				- (
					SELECT COALESCE(SUM(c.total_pendente), 0)
					FROM financeiro_tarefas_contas c
					WHERE c.tarefa_id = f.tarefa_id
					  AND c.tipo = 'pagar'
				)
		WHERE f.tarefa_id = ?
	`, tarefaID)

	return err
}

func (r *Repository) CriarConta(
	ctx context.Context,
	tarefaID uint64,
	req CriarContaTarefaRequest,
) (uint64, error) {
	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO financeiro_tarefas_contas (
			tarefa_id,
			tipo,
			nome,
			descricao,
			pessoa,
			data_emissao,
			data_vencimento,
			valor_total,
			quantidade_parcelas,
			total_pago,
			total_pendente,
			observacao
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
	`,
		tarefaID,
		req.Tipo,
		req.Nome,
		req.Descricao,
		req.Pessoa,
		req.DataEmissao,
		req.DataVencimento,
		req.ValorTotal,
		req.QuantidadeParcelas,
		req.ValorTotal,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := r.RecalcularFinanceiro(ctx, tarefaID); err != nil {
		return 0, err
	}

	return uint64(id), nil
}

func (r *Repository) BuscarConta(ctx context.Context, contaID uint64) (*ContaFinanceiraTarefa, error) {
	conta := &ContaFinanceiraTarefa{}

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			id,
			tarefa_id,
			tipo,
			nome,
			COALESCE(descricao, ''),
			COALESCE(pessoa, ''),
			data_emissao,
			data_vencimento,
			valor_total,
			quantidade_parcelas,
			total_pago,
			total_pendente,
			status,
			COALESCE(observacao, ''),
			criado_em,
			atualizado_em
		FROM financeiro_tarefas_contas
		WHERE id = ?
	`, contaID).Scan(
		&conta.ID,
		&conta.TarefaID,
		&conta.Tipo,
		&conta.Nome,
		&conta.Descricao,
		&conta.Pessoa,
		&conta.DataEmissao,
		&conta.DataVencimento,
		&conta.ValorTotal,
		&conta.QuantidadeParcelas,
		&conta.TotalPago,
		&conta.TotalPendente,
		&conta.Status,
		&conta.Observacao,
		&conta.CriadoEm,
		&conta.AtualizadoEm,
	)

	if err != nil {
		return nil, err
	}

	return conta, nil
}

func (r *Repository) ListarContas(ctx context.Context, tarefaID uint64) ([]ContaFinanceiraTarefa, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			id,
			tarefa_id,
			tipo,
			nome,
			COALESCE(descricao, ''),
			COALESCE(pessoa, ''),
			data_emissao,
			data_vencimento,
			valor_total,
			quantidade_parcelas,
			total_pago,
			total_pendente,
			status,
			COALESCE(observacao, ''),
			criado_em,
			atualizado_em
		FROM financeiro_tarefas_contas
		WHERE tarefa_id = ?
		ORDER BY criado_em DESC
	`, tarefaID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	contas := []ContaFinanceiraTarefa{}

	for rows.Next() {
		var c ContaFinanceiraTarefa

		err := rows.Scan(
			&c.ID,
			&c.TarefaID,
			&c.Tipo,
			&c.Nome,
			&c.Descricao,
			&c.Pessoa,
			&c.DataEmissao,
			&c.DataVencimento,
			&c.ValorTotal,
			&c.QuantidadeParcelas,
			&c.TotalPago,
			&c.TotalPendente,
			&c.Status,
			&c.Observacao,
			&c.CriadoEm,
			&c.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		contas = append(contas, c)
	}

	return contas, rows.Err()
}

func (r *Repository) ExcluirConta(ctx context.Context, contaID uint64) error {
	var tarefaID uint64

	err := r.DB.QueryRowContext(ctx, `
		SELECT tarefa_id
		FROM financeiro_tarefas_contas
		WHERE id = ?
	`, contaID).Scan(&tarefaID)

	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("conta não encontrada")
	}
	if err != nil {
		return err
	}

	_, err = r.DB.ExecContext(ctx, `
		DELETE FROM financeiro_tarefas_contas
		WHERE id = ?
	`, contaID)

	if err != nil {
		return err
	}

	return r.RecalcularFinanceiro(ctx, tarefaID)
}

func (r *Repository) BuscarTarefaIDConta(ctx context.Context, contaID uint64) (uint64, error) {
	var tarefaID uint64

	err := r.DB.QueryRowContext(ctx, `
		SELECT tarefa_id
		FROM financeiro_tarefas_contas
		WHERE id = ?
	`, contaID).Scan(&tarefaID)

	return tarefaID, err
}

func (r *Repository) CriarParcela(
	ctx context.Context,
	contaID uint64,
	req CriarParcelaTarefaRequest,
) (uint64, error) {
	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO financeiro_tarefas_parcelas (
			conta_id,
			numero_parcela,
			valor,
			valor_pago,
			valor_pendente,
			data_vencimento,
			observacao
		) VALUES (?, ?, ?, 0, ?, ?, ?)
	`,
		contaID,
		req.NumeroParcela,
		req.Valor,
		req.Valor,
		req.DataVencimento,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := r.RecalcularConta(ctx, contaID); err != nil {
		return 0, err
	}

	return uint64(id), nil
}

func (r *Repository) BuscarParcela(ctx context.Context, parcelaID uint64) (*ParcelaFinanceiraTarefa, error) {
	p := &ParcelaFinanceiraTarefa{}

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			id,
			conta_id,
			numero_parcela,
			valor,
			valor_pago,
			valor_pendente,
			data_vencimento,
			data_pagamento,
			status,
			COALESCE(observacao, ''),
			criado_em,
			atualizado_em
		FROM financeiro_tarefas_parcelas
		WHERE id = ?
	`, parcelaID).Scan(
		&p.ID,
		&p.ContaID,
		&p.NumeroParcela,
		&p.Valor,
		&p.ValorPago,
		&p.ValorPendente,
		&p.DataVencimento,
		&p.DataPagamento,
		&p.Status,
		&p.Observacao,
		&p.CriadoEm,
		&p.AtualizadoEm,
	)

	if err != nil {
		return nil, err
	}

	return p, nil
}

func (r *Repository) ListarParcelas(ctx context.Context, contaID uint64) ([]ParcelaFinanceiraTarefa, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			id,
			conta_id,
			numero_parcela,
			valor,
			valor_pago,
			valor_pendente,
			data_vencimento,
			data_pagamento,
			status,
			COALESCE(observacao, ''),
			criado_em,
			atualizado_em
		FROM financeiro_tarefas_parcelas
		WHERE conta_id = ?
		ORDER BY numero_parcela ASC
	`, contaID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parcelas := []ParcelaFinanceiraTarefa{}

	for rows.Next() {
		var p ParcelaFinanceiraTarefa

		err := rows.Scan(
			&p.ID,
			&p.ContaID,
			&p.NumeroParcela,
			&p.Valor,
			&p.ValorPago,
			&p.ValorPendente,
			&p.DataVencimento,
			&p.DataPagamento,
			&p.Status,
			&p.Observacao,
			&p.CriadoEm,
			&p.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		parcelas = append(parcelas, p)
	}

	return parcelas, rows.Err()
}

func (r *Repository) RecalcularConta(ctx context.Context, contaID uint64) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE financeiro_tarefas_contas c
		SET
			c.total_pago = (
				SELECT COALESCE(SUM(p.valor_pago), 0)
				FROM financeiro_tarefas_parcelas p
				WHERE p.conta_id = c.id
			),
			c.total_pendente = GREATEST(
				c.valor_total - (
					SELECT COALESCE(SUM(p.valor_pago), 0)
					FROM financeiro_tarefas_parcelas p
					WHERE p.conta_id = c.id
				),
				0
			),
			c.status = CASE
				WHEN (
					SELECT COALESCE(SUM(p.valor_pago), 0)
					FROM financeiro_tarefas_parcelas p
					WHERE p.conta_id = c.id
				) >= c.valor_total THEN 'pago'
				WHEN (
					SELECT COALESCE(SUM(p.valor_pago), 0)
					FROM financeiro_tarefas_parcelas p
					WHERE p.conta_id = c.id
				) > 0 THEN 'parcial'
				ELSE 'pendente'
			END
		WHERE c.id = ?
	`, contaID)

	if err != nil {
		return err
	}

	tarefaID, err := r.BuscarTarefaIDConta(ctx, contaID)
	if err != nil {
		return err
	}

	return r.RecalcularFinanceiro(ctx, tarefaID)
}

func (r *Repository) CriarPagamento(
	ctx context.Context,
	parcelaID uint64,
	req RegistrarPagamentoTarefaRequest,
) (uint64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var contaID uint64
	var valor float64
	var valorPago float64

	err = tx.QueryRowContext(ctx, `
		SELECT conta_id, valor, valor_pago
		FROM financeiro_tarefas_parcelas
		WHERE id = ?
		FOR UPDATE
	`, parcelaID).Scan(&contaID, &valor, &valorPago)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("parcela não encontrada")
	}
	if err != nil {
		return 0, err
	}

	pendente := valor - valorPago

	if req.Valor <= 0 {
		return 0, errors.New("valor do pagamento deve ser maior que zero")
	}

	if req.Valor > pendente {
		return 0, errors.New("pagamento maior que o valor pendente")
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO financeiro_tarefas_pagamentos (
			parcela_id,
			valor,
			data_pagamento,
			forma_pagamento,
			observacao
		) VALUES (?, ?, ?, ?, ?)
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

	novoPago := valorPago + req.Valor
	novoPendente := valor - novoPago

	status := "pendente"
	var dataPagamento interface{}

	if novoPago > 0 {
		status = "parcial"
	}

	if novoPendente <= 0 {
		status = "pago"
		dataPagamento = req.DataPagamento
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE financeiro_tarefas_parcelas
		SET
			valor_pago = ?,
			valor_pendente = ?,
			status = ?,
			data_pagamento = ?
		WHERE id = ?
	`,
		novoPago,
		novoPendente,
		status,
		dataPagamento,
		parcelaID,
	)

	if err != nil {
		return 0, err
	}

	var tarefaID uint64

	err = tx.QueryRowContext(ctx, `
		SELECT tarefa_id
		FROM financeiro_tarefas_contas
		WHERE id = ?
	`, contaID).Scan(&tarefaID)

	if err != nil {
		return 0, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE financeiro_tarefas_contas c
		SET
			c.total_pago = (
				SELECT COALESCE(SUM(p.valor_pago), 0)
				FROM financeiro_tarefas_parcelas p
				WHERE p.conta_id = c.id
			),
			c.total_pendente = GREATEST(
				c.valor_total - (
					SELECT COALESCE(SUM(p.valor_pago), 0)
					FROM financeiro_tarefas_parcelas p
					WHERE p.conta_id = c.id
				),
				0
			),
			c.status = CASE
				WHEN (
					SELECT COALESCE(SUM(p.valor_pago), 0)
					FROM financeiro_tarefas_parcelas p
					WHERE p.conta_id = c.id
				) >= c.valor_total THEN 'pago'
				WHEN (
					SELECT COALESCE(SUM(p.valor_pago), 0)
					FROM financeiro_tarefas_parcelas p
					WHERE p.conta_id = c.id
				) > 0 THEN 'parcial'
				ELSE 'pendente'
			END
		WHERE c.id = ?
	`, contaID)

	if err != nil {
		return 0, err
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE financeiro_tarefas f
		SET
			f.valor_gasto = (
				SELECT COALESCE(SUM(c.total_pago), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.valor_reservado = (
				SELECT COALESCE(SUM(c.total_pendente), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.valor_saido = (
				SELECT COALESCE(SUM(c.total_pago), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.saldo = f.valor_planejado - (
				SELECT COALESCE(SUM(c.total_pago), 0)
				FROM financeiro_tarefas_contas c
				WHERE c.tarefa_id = f.tarefa_id
				  AND c.tipo = 'pagar'
			),
			f.disponivel = f.valor_planejado
				- (
					SELECT COALESCE(SUM(c.total_pago), 0)
					FROM financeiro_tarefas_contas c
					WHERE c.tarefa_id = f.tarefa_id
					  AND c.tipo = 'pagar'
				)
				- (
					SELECT COALESCE(SUM(c.total_pendente), 0)
					FROM financeiro_tarefas_contas c
					WHERE c.tarefa_id = f.tarefa_id
					  AND c.tipo = 'pagar'
				)
		WHERE f.tarefa_id = ?
	`, tarefaID)

	if err != nil {
		return 0, err
	}

	pagamentoID, err := tx.ExecContext(ctx, `
		SELECT 1
	`)
	if err != nil {
		return 0, err
	}
	_ = pagamentoID

	var id int64
	err = tx.QueryRowContext(ctx, `
		SELECT LAST_INSERT_ID()
	`).Scan(&id)

	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return uint64(id), nil
}

func (r *Repository) ListarPagamentos(ctx context.Context, parcelaID uint64) ([]PagamentoFinanceiroTarefa, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			id,
			parcela_id,
			valor,
			data_pagamento,
			COALESCE(forma_pagamento, ''),
			COALESCE(observacao, ''),
			criado_em
		FROM financeiro_tarefas_pagamentos
		WHERE parcela_id = ?
		ORDER BY data_pagamento DESC, id DESC
	`, parcelaID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pagamentos := []PagamentoFinanceiroTarefa{}

	for rows.Next() {
		var p PagamentoFinanceiroTarefa

		err := rows.Scan(
			&p.ID,
			&p.ParcelaID,
			&p.Valor,
			&p.DataPagamento,
			&p.FormaPagamento,
			&p.Observacao,
			&p.CriadoEm,
		)

		if err != nil {
			return nil, err
		}

		pagamentos = append(pagamentos, p)
	}

	return pagamentos, rows.Err()
}


func (r *Repository) ListTarefas(
	ctx context.Context,
	processoID uint64,
) ([]TarefaListItem, error) {

	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			id,
			processo_id,
			nome,
			COALESCE(descricao, ''),
			status,
			prioridade,
			prazo,
			concluida_em,
			ordem,
			criado_em,
			atualizado_em
		FROM tarefas
		WHERE processo_id = ?
		ORDER BY
			CASE status
				WHEN 'em_andamento' THEN 1
				WHEN 'pendente' THEN 2
				WHEN 'concluida' THEN 3
				WHEN 'cancelada' THEN 4
				ELSE 5
			END,
			ordem ASC,
			id ASC
	`, processoID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tarefas := []TarefaListItem{}

	for rows.Next() {
		var t TarefaListItem

		err := rows.Scan(
			&t.ID,
			&t.ProcessoID,
			&t.Nome,
			&t.Descricao,
			&t.Status,
			&t.Prioridade,
			&t.Prazo,
			&t.ConcluidaEm,
			&t.Ordem,
			&t.CriadoEm,
			&t.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		tarefas = append(tarefas, t)
	}

	return tarefas, rows.Err()
}