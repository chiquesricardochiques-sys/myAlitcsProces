package accountspayable

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const tabela = "contas_pagar"

const colunas = `id, COALESCE(descricao, ''), COALESCE(beneficiario, ''), valor_total, valor_pago, DATE_FORMAT(vencimento, '%Y-%m-%d'), COALESCE(forma_pagamento, ''), parcelas, status, COALESCE(observacoes, ''), criado_em, atualizado_em`

// Colunas permitidas como filtro na listagem (?coluna=valor).
var colunasFiltraveis = []string{"status"}

type scanner interface {
	Scan(dest ...any) error
}

func escanear(sc scanner) (ContaPagar, error) {
	var p ContaPagar
	var tVencimento sql.NullString
	if err := sc.Scan(&p.ID, &p.Descricao, &p.Beneficiario, &p.ValorTotal, &p.ValorPago, &tVencimento, &p.FormaPagamento, &p.Parcelas, &p.Status, &p.Observacoes, &p.CriadoEm, &p.AtualizadoEm); err != nil {
		return p, err
	}
	if tVencimento.Valid {
		v := tVencimento.String
		p.Vencimento = &v
	}
	p.ValorPendente = round2(p.ValorTotal - p.ValorPago)
	hoje := time.Now().Format("2006-01-02")
	p.EmAtraso = (p.Status == "pendente" || p.Status == "parcial") && p.Vencimento != nil && *p.Vencimento < hoje
	return p, nil
}

func (r *Repository) Insert(ctx context.Context, in ContaPagarInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO contas_pagar (descricao, beneficiario, valor_total, valor_pago, vencimento, forma_pagamento, parcelas, status, observacoes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Descricao, in.Beneficiario, in.ValorTotal, in.ValorPago, in.Vencimento, in.FormaPagamento, in.Parcelas, in.Status, in.Observacoes)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in ContaPagarInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE contas_pagar SET descricao = ?, beneficiario = ?, valor_total = ?, valor_pago = ?, vencimento = ?, forma_pagamento = ?, parcelas = ?, status = ?, observacoes = ? WHERE id = ?`,
		in.Descricao, in.Beneficiario, in.ValorTotal, in.ValorPago, in.Vencimento, in.FormaPagamento, in.Parcelas, in.Status, in.Observacoes, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// MySQL devolve 0 linhas afetadas quando nada mudou; confirma se o registro existe.
	var x int
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM contas_pagar WHERE id = ?`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context, filtros map[string]string) ([]ContaPagar, error) {
	query := "SELECT " + colunas + " FROM " + tabela
	conds := []string{}
	args := []any{}
	for _, col := range colunasFiltraveis {
		if v := filtros[col]; v != "" {
			conds = append(conds, col+" = ?")
			args = append(args, v)
		}
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY vencimento ASC, id ASC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ContaPagar{}
	for rows.Next() {
		p, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*ContaPagar, error) {
	row := r.db.QueryRowContext(ctx, "SELECT "+colunas+" FROM "+tabela+" WHERE id = ?", id)
	p, err := escanear(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, "DELETE FROM "+tabela+" WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
