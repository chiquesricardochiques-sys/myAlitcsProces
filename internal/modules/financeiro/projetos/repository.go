package projetos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

type scanner interface {
	Scan(dest ...any) error
}

func scanConta(row scanner) (*Conta, error) {
	var conta Conta

	err := row.Scan(
		&conta.ID,
		&conta.ProjetoID,
		&conta.ProcessoID,
		&conta.TarefaID,
		&conta.Tipo,
		&conta.Descricao,
		&conta.PessoaNome,
		&conta.Documento,
		&conta.ValorTotal,
		&conta.QuantidadeParcelas,
		&conta.TotalPago,
		&conta.TotalPendente,
		&conta.DataEmissao,
		&conta.Status,
		&conta.Observacao,
		&conta.CriadoEm,
		&conta.AtualizadoEm,
	)

	if err != nil {
		return nil, err
	}

	return &conta, nil
}

const contaSelect = `
	SELECT
		c.id,
		c.projeto_id,
		c.processo_id,
		c.tarefa_id,
		c.tipo,
		c.descricao,
		COALESCE(c.pessoa_nome, ''),
		COALESCE(c.documento, ''),
		c.valor_total,
		c.quantidade_parcelas,
		COALESCE(p.total_pago, 0),
		GREATEST(c.valor_total - COALESCE(p.total_pago, 0), 0),
		c.data_emissao,
		c.status,
		COALESCE(c.observacao, ''),
		c.criado_em,
		c.atualizado_em
	FROM financeiro_contas c
	LEFT JOIN (
		SELECT
			fp.conta_id,
			SUM(pg.valor_pago) AS total_pago
		FROM financeiro_parcelas fp
		INNER JOIN financeiro_pagamentos pg
			ON pg.parcela_id = fp.id
		GROUP BY fp.conta_id
	) p ON p.conta_id = c.id
`

// =====================================================
// HIERARQUIA
// =====================================================

func (r *Repository) ValidarVinculo(
	ctx context.Context,
	projetoID uint64,
	processoID *uint64,
	tarefaID *uint64,
) error {
	var existe bool

	err := r.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM projetos WHERE id = ?
		)
	`, projetoID).Scan(&existe)

	if err != nil {
		return err
	}

	if !existe {
		return errors.New("projeto não encontrado")
	}

	if processoID == nil {
		if tarefaID != nil {
			return errors.New("uma tarefa precisa estar vinculada a um processo")
		}
		return nil
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM processos
			WHERE id = ? AND projeto_id = ?
		)
	`, *processoID, projetoID).Scan(&existe)

	if err != nil {
		return err
	}

	if !existe {
		return errors.New("processo não pertence ao projeto informado")
	}

	if tarefaID == nil {
		return nil
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM tarefas
			WHERE id = ? AND processo_id = ?
		)
	`, *tarefaID, *processoID).Scan(&existe)

	if err != nil {
		return err
	}

	if !existe {
		return errors.New("tarefa não pertence ao processo informado")
	}

	return nil
}

// =====================================================
// CONTAS
// =====================================================

func (r *Repository) CriarConta(
	ctx context.Context,
	req CriarContaRequest,
) (uint64, error) {
	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO financeiro_contas (
			projeto_id,
			processo_id,
			tarefa_id,
			tipo,
			descricao,
			pessoa_nome,
			documento,
			valor_total,
			quantidade_parcelas,
			data_emissao,
			status,
			observacao
		) VALUES (
			?, ?, ?, ?, ?, ?, ?, ?, ?,
			COALESCE(?, CURRENT_DATE),
			'aberta',
			?
		)
	`,
		req.ProjetoID,
		req.ProcessoID,
		req.TarefaID,
		req.Tipo,
		req.Descricao,
		req.PessoaNome,
		req.Documento,
		req.ValorTotal,
		req.QuantidadeParcelas,
		req.DataEmissao,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(id), nil
}

func (r *Repository) BuscarConta(
	ctx context.Context,
	id uint64,
) (*Conta, error) {
	query := contaSelect + ` WHERE c.id = ?`

	conta, err := scanConta(r.DB.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, err
	}

	return conta, nil
}

func (r *Repository) ListarContas(
	ctx context.Context,
	filtro FiltroContas,
) ([]Conta, error) {
	query := contaSelect + ` WHERE 1 = 1`
	args := []any{}

	if filtro.ProjetoID > 0 {
		query += ` AND c.projeto_id = ?`
		args = append(args, filtro.ProjetoID)
	}

	if filtro.ProcessoID > 0 {
		query += ` AND c.processo_id = ?`
		args = append(args, filtro.ProcessoID)
	}

	if filtro.TarefaID > 0 {
		query += ` AND c.tarefa_id = ?`
		args = append(args, filtro.TarefaID)
	}

	query += ` ORDER BY c.id DESC`

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	contas := make([]Conta, 0)

	for rows.Next() {
		conta, err := scanConta(rows)
		if err != nil {
			return nil, err
		}

		contas = append(contas, *conta)
	}

	return contas, rows.Err()
}

func (r *Repository) ExcluirConta(
	ctx context.Context,
	id uint64,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existe bool

	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM financeiro_pagamentos pg
			INNER JOIN financeiro_parcelas p
				ON p.id = pg.parcela_id
			WHERE p.conta_id = ?
		)
	`, id).Scan(&existe)

	if err != nil {
		return err
	}

	if existe {
		return errors.New("não é possível excluir uma conta que possui pagamentos")
	}

	// Movimentações manuais ou relacionadas à conta também impedem
	// que a exclusão deixe registros financeiros sem referência.
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM financeiro_movimentacoes
			WHERE conta_id = ?
		)
	`, id).Scan(&existe)

	if err != nil {
		return err
	}

	if existe {
		return errors.New("não é possível excluir uma conta que possui movimentações")
	}

	_, err = tx.ExecContext(ctx, `
		DELETE FROM financeiro_parcelas
		WHERE conta_id = ?
	`, id)

	if err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `
		DELETE FROM financeiro_contas
		WHERE id = ?
	`, id)

	if err != nil {
		return err
	}

	afetadas, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if afetadas == 0 {
		return errors.New("conta não encontrada")
	}

	return tx.Commit()
}

// =====================================================
// PARCELAS
// =====================================================

func (r *Repository) CriarParcela(
	ctx context.Context,
	contaID uint64,
	req CriarParcelaRequest,
) (uint64, error) {
	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO financeiro_parcelas (
			conta_id,
			numero_parcela,
			valor,
			data_vencimento,
			status,
			observacao
		) VALUES (?, ?, ?, ?, 'pendente', ?)
	`,
		contaID,
		req.NumeroParcela,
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

	return uint64(id), nil
}

func (r *Repository) ListarParcelas(
	ctx context.Context,
	contaID uint64,
) ([]Parcela, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			p.id,
			p.conta_id,
			p.numero_parcela,
			p.valor,
			COALESCE(pg.total_pago, 0),
			GREATEST(p.valor - COALESCE(pg.total_pago, 0), 0),
			p.data_vencimento,
			p.status,
			COALESCE(p.observacao, ''),
			p.criado_em,
			p.atualizado_em
		FROM financeiro_parcelas p
		LEFT JOIN (
			SELECT
				parcela_id,
				SUM(valor_pago) AS total_pago
			FROM financeiro_pagamentos
			GROUP BY parcela_id
		) pg ON pg.parcela_id = p.id
		WHERE p.conta_id = ?
		ORDER BY p.numero_parcela
	`, contaID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parcelas := make([]Parcela, 0)

	for rows.Next() {
		var p Parcela

		err := rows.Scan(
			&p.ID,
			&p.ContaID,
			&p.NumeroParcela,
			&p.Valor,
			&p.ValorPago,
			&p.ValorPendente,
			&p.DataVencimento,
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

// =====================================================
// PAGAMENTOS + MOVIMENTAÇÕES
// =====================================================

func (r *Repository) BuscarParcela(
	ctx context.Context,
	parcelaID uint64,
) (uint64, float64, error) {
	var contaID uint64
	var valor float64

	err := r.DB.QueryRowContext(ctx, `
		SELECT conta_id, valor
		FROM financeiro_parcelas
		WHERE id = ?
	`, parcelaID).Scan(&contaID, &valor)

	return contaID, valor, err
}

func (r *Repository) CriarPagamento(
	ctx context.Context,
	parcelaID uint64,
	req CriarPagamentoRequest,
) (uint64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var (
		valorParcela float64
		contaID      uint64
		projetoID    uint64
		tipoConta    string
		descricao    string
		pessoaNome   string
	)

	// Bloqueia a parcela e consulta os dados da conta.
	err = tx.QueryRowContext(ctx, `
		SELECT
			p.valor,
			c.id,
			c.projeto_id,
			c.tipo,
			c.descricao,
			COALESCE(c.pessoa_nome, '')
		FROM financeiro_parcelas p
		INNER JOIN financeiro_contas c
			ON c.id = p.conta_id
		WHERE p.id = ?
		FOR UPDATE
	`, parcelaID).Scan(
		&valorParcela,
		&contaID,
		&projetoID,
		&tipoConta,
		&descricao,
		&pessoaNome,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("parcela não encontrada")
		}
		return 0, err
	}

	var totalPago float64

	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(valor_pago), 0)
		FROM financeiro_pagamentos
		WHERE parcela_id = ?
	`, parcelaID).Scan(&totalPago)

	if err != nil {
		return 0, err
	}

	if req.ValorPago > valorParcela-totalPago+0.001 {
		return 0, errors.New("pagamento ultrapassa o valor pendente da parcela")
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO financeiro_pagamentos (
			parcela_id,
			valor_pago,
			data_pagamento,
			forma_pagamento,
			observacao
		) VALUES (?, ?, ?, ?, ?)
	`,
		parcelaID,
		req.ValorPago,
		req.DataPagamento,
		req.FormaPagamento,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	pagamentoID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	novoTotal := totalPago + req.ValorPago

	statusParcela := "parcial"
	if novoTotal >= valorParcela-0.001 {
		statusParcela = "paga"
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE financeiro_parcelas
		SET
			status = ?,
			atualizado_em = CURRENT_TIMESTAMP
		WHERE id = ?
	`, statusParcela, parcelaID)

	if err != nil {
		return 0, err
	}

	// Atualiza o status da conta respeitando o ENUM real:
	// aberta, parcial, quitada ou cancelada.
	var totalPagoConta float64

	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(pg.valor_pago), 0)
		FROM financeiro_pagamentos pg
		INNER JOIN financeiro_parcelas p
			ON p.id = pg.parcela_id
		WHERE p.conta_id = ?
	`, contaID).Scan(&totalPagoConta)

	if err != nil {
		return 0, err
	}

	var valorTotalConta float64

	err = tx.QueryRowContext(ctx, `
		SELECT valor_total
		FROM financeiro_contas
		WHERE id = ?
	`, contaID).Scan(&valorTotalConta)

	if err != nil {
		return 0, err
	}

	statusConta := "aberta"

	if totalPagoConta > 0.001 {
		statusConta = "parcial"
	}

	if totalPagoConta >= valorTotalConta-0.001 {
		statusConta = "quitada"
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE financeiro_contas
		SET
			status = ?,
			atualizado_em = CURRENT_TIMESTAMP
		WHERE id = ?
		  AND status <> 'cancelada'
	`, statusConta, contaID)

	if err != nil {
		return 0, err
	}

	// Registra o movimento real de dinheiro.
	// Conta do tipo pagar = saída.
	// Conta do tipo receber = entrada.
	movimentoTipo := ""
	origem := ""
	destino := ""

	if tipoConta == "pagar" {
		movimentoTipo = "saida"
		origem = "Projeto"
		destino = pessoaNome
	} else if tipoConta == "receber" {
		movimentoTipo = "entrada"
		origem = pessoaNome
		destino = "Projeto"
	} else {
		return 0, fmt.Errorf("tipo de conta inválido: %s", tipoConta)
	}

	if origem == "" {
		origem = "Não informado"
	}

	if destino == "" {
		destino = "Não informado"
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO financeiro_movimentacoes (
			projeto_id,
			conta_id,
			parcela_id,
			pagamento_id,
			tipo,
			origem,
			destino,
			descricao,
			valor,
			forma_pagamento,
			data_movimentacao,
			observacao
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		projetoID,
		contaID,
		parcelaID,
		pagamentoID,
		movimentoTipo,
		origem,
		destino,
		descricao,
		req.ValorPago,
		req.FormaPagamento,
		req.DataPagamento,
		req.Observacao,
	)

	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return uint64(pagamentoID), nil
}

func (r *Repository) ListarPagamentos(
	ctx context.Context,
	parcelaID uint64,
) ([]Pagamento, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT
			id,
			parcela_id,
			valor_pago,
			data_pagamento,
			forma_pagamento,
			COALESCE(observacao, ''),
			criado_em
		FROM financeiro_pagamentos
		WHERE parcela_id = ?
		ORDER BY data_pagamento DESC, id DESC
	`, parcelaID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pagamentos := make([]Pagamento, 0)

	for rows.Next() {
		var p Pagamento

		if err := rows.Scan(
			&p.ID,
			&p.ParcelaID,
			&p.ValorPago,
			&p.DataPagamento,
			&p.FormaPagamento,
			&p.Observacao,
			&p.CriadoEm,
		); err != nil {
			return nil, err
		}

		pagamentos = append(pagamentos, p)
	}

	return pagamentos, rows.Err()
}

// =====================================================
// RESUMO FINANCEIRO GLOBAL OU POR PROJETO
// =====================================================

func (r *Repository) BuscarResumo(
	ctx context.Context,
	projetoID uint64,
) (*ResumoFinanceiro, error) {
	resumo := &ResumoFinanceiro{
		ProjetoID: projetoID,
	}

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN tipo = 'pagar' THEN valor_total ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN tipo = 'receber' THEN valor_total ELSE 0 END), 0)
		FROM financeiro_contas
		WHERE status <> 'cancelada'
		  AND (? = 0 OR projeto_id = ?)
	`, projetoID, projetoID).Scan(
		&resumo.TotalPagar,
		&resumo.TotalReceber,
	)

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN c.tipo = 'pagar' THEN pg.valor_pago ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN c.tipo = 'receber' THEN pg.valor_pago ELSE 0 END), 0)
		FROM financeiro_pagamentos pg
		INNER JOIN financeiro_parcelas p
			ON p.id = pg.parcela_id
		INNER JOIN financeiro_contas c
			ON c.id = p.conta_id
		WHERE c.status <> 'cancelada'
		  AND (? = 0 OR c.projeto_id = ?)
	`, projetoID, projetoID).Scan(
		&resumo.TotalPago,
		&resumo.TotalRecebido,
	)

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN tipo = 'entrada' THEN valor ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN tipo = 'saida' THEN valor ELSE 0 END), 0)
		FROM financeiro_movimentacoes
		WHERE (? = 0 OR projeto_id = ?)
	`, projetoID, projetoID).Scan(
		&resumo.TotalEntradas,
		&resumo.TotalSaidas,
	)

	if err != nil {
		return nil, err
	}

	resumo.TotalAPagar = resumo.TotalPagar - resumo.TotalPago
	if resumo.TotalAPagar < 0 {
		resumo.TotalAPagar = 0
	}

	resumo.TotalAReceber = resumo.TotalReceber - resumo.TotalRecebido
	if resumo.TotalAReceber < 0 {
		resumo.TotalAReceber = 0
	}

	resumo.SaldoMovimentado = resumo.TotalEntradas - resumo.TotalSaidas

	return resumo, nil
}

// =====================================================
// EXTRATO DE MOVIMENTAÇÕES
// =====================================================

func (r *Repository) ListarMovimentacoes(
	ctx context.Context,
	filtro FiltroMovimentacoes,
) ([]Movimentacao, error) {
	query := `
		SELECT
			id,
			projeto_id,
			conta_id,
			parcela_id,
			pagamento_id,
			tipo,
			COALESCE(origem, ''),
			COALESCE(destino, ''),
			descricao,
			valor,
			COALESCE(forma_pagamento, 'outro'),
			data_movimentacao,
			COALESCE(observacao, ''),
			criado_em
		FROM financeiro_movimentacoes
		WHERE 1 = 1
	`

	args := []any{}

	if filtro.ProjetoID > 0 {
		query += ` AND projeto_id = ?`
		args = append(args, filtro.ProjetoID)
	}

	if filtro.Tipo != "" {
		query += ` AND tipo = ?`
		args = append(args, filtro.Tipo)
	}

	query += ` ORDER BY data_movimentacao DESC, id DESC`

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movimentacoes := make([]Movimentacao, 0)

	for rows.Next() {
		var m Movimentacao
		var projetoID, contaID, parcelaID, pagamentoID sql.NullInt64

		err := rows.Scan(
			&m.ID,
			&projetoID,
			&contaID,
			&parcelaID,
			&pagamentoID,
			&m.Tipo,
			&m.Origem,
			&m.Destino,
			&m.Descricao,
			&m.Valor,
			&m.FormaPagamento,
			&m.DataMovimentacao,
			&m.Observacao,
			&m.CriadoEm,
		)

		if err != nil {
			return nil, err
		}

		if projetoID.Valid {
			v := uint64(projetoID.Int64)
			m.ProjetoID = &v
		}
		if contaID.Valid {
			v := uint64(contaID.Int64)
			m.ContaID = &v
		}
		if parcelaID.Valid {
			v := uint64(parcelaID.Int64)
			m.ParcelaID = &v
		}
		if pagamentoID.Valid {
			v := uint64(pagamentoID.Int64)
			m.PagamentoID = &v
		}

		movimentacoes = append(movimentacoes, m)
	}

	return movimentacoes, rows.Err()
}

// =====================================================
// RESUMO FINANCEIRO POR PROCESSO
// =====================================================

func (r *Repository) BuscarResumoProcesso(
	ctx context.Context,
	processoID uint64,
) (*ResumoFinanceiroProcesso, error) {

	resumo := &ResumoFinanceiroProcesso{}

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.projeto_id,
			p.nome,
			pr.nome,

			COALESCE((
				SELECT SUM(c.valor_total)
				FROM financeiro_contas c
				WHERE c.processo_id = p.id
				  AND c.status <> 'cancelada'
				  AND c.tipo = 'pagar'
			), 0),

			COALESCE((
				SELECT SUM(pg.valor_pago)
				FROM financeiro_pagamentos pg
				INNER JOIN financeiro_parcelas fp
					ON fp.id = pg.parcela_id
				INNER JOIN financeiro_contas c
					ON c.id = fp.conta_id
				WHERE c.processo_id = p.id
				  AND c.status <> 'cancelada'
				  AND c.tipo = 'pagar'
			), 0),

			COALESCE((
				SELECT SUM(c.valor_total)
				FROM financeiro_contas c
				WHERE c.processo_id = p.id
				  AND c.status <> 'cancelada'
				  AND c.tipo = 'receber'
			), 0),

			COALESCE((
				SELECT SUM(pg.valor_pago)
				FROM financeiro_pagamentos pg
				INNER JOIN financeiro_parcelas fp
					ON fp.id = pg.parcela_id
				INNER JOIN financeiro_contas c
					ON c.id = fp.conta_id
				WHERE c.processo_id = p.id
				  AND c.status <> 'cancelada'
				  AND c.tipo = 'receber'
			), 0),

			COALESCE((
				SELECT SUM(m.valor)
				FROM financeiro_movimentacoes m
				INNER JOIN financeiro_contas c
					ON c.id = m.conta_id
				WHERE c.processo_id = p.id
				  AND c.status <> 'cancelada'
				  AND m.tipo = 'entrada'
			), 0),

			COALESCE((
				SELECT SUM(m.valor)
				FROM financeiro_movimentacoes m
				INNER JOIN financeiro_contas c
					ON c.id = m.conta_id
				WHERE c.processo_id = p.id
				  AND c.status <> 'cancelada'
				  AND m.tipo = 'saida'
			), 0)

		FROM processos p
		INNER JOIN projetos pr
			ON pr.id = p.projeto_id
		WHERE p.id = ?
	`, processoID).Scan(
		&resumo.ProcessoID,
		&resumo.ProjetoID,
		&resumo.ProcessoNome,
		&resumo.ProjetoNome,
		&resumo.TotalPagar,
		&resumo.TotalPago,
		&resumo.TotalReceber,
		&resumo.TotalRecebido,
		&resumo.TotalEntradas,
		&resumo.TotalSaidas,
	)

	if err != nil {
		return nil, err
	}

	resumo.TotalAPagar = resumo.TotalPagar - resumo.TotalPago
	if resumo.TotalAPagar < 0 {
		resumo.TotalAPagar = 0
	}

	resumo.TotalAReceber = resumo.TotalReceber - resumo.TotalRecebido
	if resumo.TotalAReceber < 0 {
		resumo.TotalAReceber = 0
	}

	resumo.SaldoMovimentado =
		resumo.TotalEntradas - resumo.TotalSaidas

	return resumo, nil
}

// =====================================================
// RESUMO FINANCEIRO POR TAREFA
// =====================================================

func (r *Repository) BuscarResumoFinanceiroTarefa(
	ctx context.Context,
	tarefaID uint64,
) (*ResumoFinanceiroTarefa, error) {
	resumo := &ResumoFinanceiroTarefa{}

	err := r.DB.QueryRowContext(ctx, `
		SELECT
			t.id,
			t.processo_id,
			p.projeto_id,

			-- Total das contas a pagar
			COALESCE((
				SELECT SUM(c.valor_total)
				FROM financeiro_contas c
				WHERE c.tarefa_id = t.id
				  AND c.tipo = 'pagar'
				  AND c.status <> 'cancelada'
			), 0),

			-- Total efetivamente pago
			COALESCE((
				SELECT SUM(pg.valor_pago)
				FROM financeiro_pagamentos pg
				INNER JOIN financeiro_parcelas fp
					ON fp.id = pg.parcela_id
				INNER JOIN financeiro_contas c
					ON c.id = fp.conta_id
				WHERE c.tarefa_id = t.id
				  AND c.tipo = 'pagar'
				  AND c.status <> 'cancelada'
				  AND fp.status <> 'cancelada'
			), 0),

			-- Total das contas a receber
			COALESCE((
				SELECT SUM(c.valor_total)
				FROM financeiro_contas c
				WHERE c.tarefa_id = t.id
				  AND c.tipo = 'receber'
				  AND c.status <> 'cancelada'
			), 0),

			-- Total efetivamente recebido
			COALESCE((
				SELECT SUM(pg.valor_pago)
				FROM financeiro_pagamentos pg
				INNER JOIN financeiro_parcelas fp
					ON fp.id = pg.parcela_id
				INNER JOIN financeiro_contas c
					ON c.id = fp.conta_id
				WHERE c.tarefa_id = t.id
				  AND c.tipo = 'receber'
				  AND c.status <> 'cancelada'
				  AND fp.status <> 'cancelada'
			), 0),

			-- Entradas movimentadas pelas contas da tarefa
			COALESCE((
				SELECT SUM(m.valor)
				FROM financeiro_movimentacoes m
				INNER JOIN financeiro_contas c
					ON c.id = m.conta_id
				WHERE c.tarefa_id = t.id
				  AND c.status <> 'cancelada'
				  AND m.tipo = 'entrada'
			), 0),

			-- Saídas movimentadas pelas contas da tarefa
			COALESCE((
				SELECT SUM(m.valor)
				FROM financeiro_movimentacoes m
				INNER JOIN financeiro_contas c
					ON c.id = m.conta_id
				WHERE c.tarefa_id = t.id
				  AND c.status <> 'cancelada'
				  AND m.tipo = 'saida'
			), 0)

		FROM tarefas t
		INNER JOIN processos p
			ON p.id = t.processo_id
		WHERE t.id = ?
	`, tarefaID).Scan(
		&resumo.TarefaID,
		&resumo.ProcessoID,
		&resumo.ProjetoID,
		&resumo.TotalPagar,
		&resumo.TotalPago,
		&resumo.TotalReceber,
		&resumo.TotalRecebido,
		&resumo.TotalEntradas,
		&resumo.TotalSaidas,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("tarefa não encontrada")
		}
		return nil, err
	}

	resumo.TotalAPagar = resumo.TotalPagar - resumo.TotalPago
	if resumo.TotalAPagar < 0 {
		resumo.TotalAPagar = 0
	}

	resumo.TotalAReceber = resumo.TotalReceber - resumo.TotalRecebido
	if resumo.TotalAReceber < 0 {
		resumo.TotalAReceber = 0
	}

	resumo.SaldoMovimentado = resumo.TotalEntradas - resumo.TotalSaidas

	return resumo, nil
}