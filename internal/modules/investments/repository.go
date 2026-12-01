package investments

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

const tabela = "investimentos"

const colunas = `id, tipo, COALESCE(descricao, ''), COALESCE(origem, ''), investidor_id, projeto_id, valor, DATE_FORMAT(data_recebimento, '%Y-%m-%d'), COALESCE(forma_pagamento, ''), status, COALESCE(observacoes, ''), criado_em, atualizado_em`

// Colunas permitidas como filtro na listagem (?coluna=valor).
var colunasFiltraveis = []string{"tipo", "status"}

type scanner interface {
	Scan(dest ...any) error
}

func escanear(sc scanner) (Investimento, error) {
	var p Investimento
	var tInvestidorID sql.NullInt64
	var tProjetoID sql.NullInt64
	var tDataRecebimento sql.NullString
	if err := sc.Scan(&p.ID, &p.Tipo, &p.Descricao, &p.Origem, &tInvestidorID, &tProjetoID, &p.Valor, &tDataRecebimento, &p.FormaPagamento, &p.Status, &p.Observacoes, &p.CriadoEm, &p.AtualizadoEm); err != nil {
		return p, err
	}
	if tInvestidorID.Valid {
		v := tInvestidorID.Int64
		p.InvestidorID = &v
	}
	if tProjetoID.Valid {
		v := tProjetoID.Int64
		p.ProjetoID = &v
	}
	if tDataRecebimento.Valid {
		v := tDataRecebimento.String
		p.DataRecebimento = &v
	}
	return p, nil
}

func (r *Repository) Insert(ctx context.Context, in InvestimentoInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO investimentos (tipo, descricao, origem, investidor_id, projeto_id, valor, data_recebimento, forma_pagamento, status, observacoes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Tipo, in.Descricao, in.Origem, in.InvestidorID, in.ProjetoID, in.Valor, in.DataRecebimento, in.FormaPagamento, in.Status, in.Observacoes)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in InvestimentoInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE investimentos SET tipo = ?, descricao = ?, origem = ?, investidor_id = ?, projeto_id = ?, valor = ?, data_recebimento = ?, forma_pagamento = ?, status = ?, observacoes = ? WHERE id = ?`,
		in.Tipo, in.Descricao, in.Origem, in.InvestidorID, in.ProjetoID, in.Valor, in.DataRecebimento, in.FormaPagamento, in.Status, in.Observacoes, id)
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
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM investimentos WHERE id = ?`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context, filtros map[string]string) ([]Investimento, error) {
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
	query += " ORDER BY data_recebimento DESC, id DESC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Investimento{}
	for rows.Next() {
		p, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Investimento, error) {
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
