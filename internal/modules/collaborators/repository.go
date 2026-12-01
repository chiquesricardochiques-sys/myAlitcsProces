package collaborators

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

const tabela = "colaboradores"

const colunas = `id, COALESCE(nome, ''), COALESCE(email, ''), COALESCE(telefone, ''), COALESCE(funcao, ''), COALESCE(tipo, ''), COALESCE(observacoes, ''), status, criado_em, atualizado_em`

// Colunas permitidas como filtro na listagem (?coluna=valor).
var colunasFiltraveis = []string{"tipo", "status"}

type scanner interface {
	Scan(dest ...any) error
}

func escanear(sc scanner) (Colaborador, error) {
	var p Colaborador
	if err := sc.Scan(&p.ID, &p.Nome, &p.Email, &p.Telefone, &p.Funcao, &p.Tipo, &p.Observacoes, &p.Status, &p.CriadoEm, &p.AtualizadoEm); err != nil {
		return p, err
	}
	return p, nil
}

func (r *Repository) Insert(ctx context.Context, in ColaboradorInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO colaboradores (nome, email, telefone, funcao, tipo, observacoes, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.Nome, in.Email, in.Telefone, in.Funcao, in.Tipo, in.Observacoes, in.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in ColaboradorInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE colaboradores SET nome = ?, email = ?, telefone = ?, funcao = ?, tipo = ?, observacoes = ?, status = ? WHERE id = ?`,
		in.Nome, in.Email, in.Telefone, in.Funcao, in.Tipo, in.Observacoes, in.Status, id)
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
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM colaboradores WHERE id = ?`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context, filtros map[string]string) ([]Colaborador, error) {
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
	query += " ORDER BY nome ASC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Colaborador{}
	for rows.Next() {
		p, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Colaborador, error) {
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
