package fixedpayables

import (
	"context"
	"database/sql"
	"strings"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const tabela = "pagamentos_fixos"

const colunas = `id, COALESCE(descricao, ''), COALESCE(beneficiario, ''), valor, periodicidade, dia_vencimento, DATE_FORMAT(data_inicio, '%Y-%m-%d'), DATE_FORMAT(data_fim, '%Y-%m-%d'), COALESCE(forma_pagamento, ''), status, COALESCE(observacoes, ''), criado_em, atualizado_em`

// Colunas permitidas como filtro na listagem (?coluna=valor).
var colunasFiltraveis = []string{"periodicidade", "status"}

type scanner interface {
	Scan(dest ...any) error
}

func escanear(sc scanner) (PagamentoFixo, error) {
	var p PagamentoFixo
	var tDataInicio sql.NullString
	var tDataFim sql.NullString
	if err := sc.Scan(&p.ID, &p.Descricao, &p.Beneficiario, &p.Valor, &p.Periodicidade, &p.DiaVencimento, &tDataInicio, &tDataFim, &p.FormaPagamento, &p.Status, &p.Observacoes, &p.CriadoEm, &p.AtualizadoEm); err != nil {
		return p, err
	}
	if tDataInicio.Valid {
		v := tDataInicio.String
		p.DataInicio = &v
	}
	if tDataFim.Valid {
		v := tDataFim.String
		p.DataFim = &v
	}
	p.ValorMensalEquivalente = round2(p.Valor * ocorrenciasAno[p.Periodicidade] / 12)
	return p, nil
}

func (r *Repository) Insert(ctx context.Context, in PagamentoFixoInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO pagamentos_fixos (descricao, beneficiario, valor, periodicidade, dia_vencimento, data_inicio, data_fim, forma_pagamento, status, observacoes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Descricao, in.Beneficiario, in.Valor, in.Periodicidade, in.DiaVencimento, in.DataInicio, in.DataFim, in.FormaPagamento, in.Status, in.Observacoes)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in PagamentoFixoInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE pagamentos_fixos SET descricao = ?, beneficiario = ?, valor = ?, periodicidade = ?, dia_vencimento = ?, data_inicio = ?, data_fim = ?, forma_pagamento = ?, status = ?, observacoes = ? WHERE id = ?`,
		in.Descricao, in.Beneficiario, in.Valor, in.Periodicidade, in.DiaVencimento, in.DataInicio, in.DataFim, in.FormaPagamento, in.Status, in.Observacoes, id)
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
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM pagamentos_fixos WHERE id = ?`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context, filtros map[string]string) ([]PagamentoFixo, error) {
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
	query += " ORDER BY descricao ASC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []PagamentoFixo{}
	for rows.Next() {
		p, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*PagamentoFixo, error) {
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
