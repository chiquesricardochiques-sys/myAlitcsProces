package projects

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Insert(ctx context.Context, in ProjectInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO projetos (nome, descricao, status) VALUES (?, ?, ?)`,
		in.Nome, in.Descricao, in.Status)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in ProjectInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE projetos SET nome = ?, descricao = ?, status = ? WHERE id = ?`,
		in.Nome, in.Descricao, in.Status, id)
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
	// MySQL retorna 0 linhas afetadas quando nada mudou; confirma se o registro existe.
	var exists int
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM projetos WHERE id = ?`, id).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context) ([]Project, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, nome, COALESCE(descricao, ''), status, criado_em, atualizado_em
		 FROM projetos ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Nome, &p.Descricao, &p.Status, &p.CriadoEm, &p.AtualizadoEm); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Project, error) {
	var p Project
	err := r.db.QueryRowContext(ctx,
		`SELECT id, nome, COALESCE(descricao, ''), status, criado_em, atualizado_em
		 FROM projetos WHERE id = ?`, id).
		Scan(&p.ID, &p.Nome, &p.Descricao, &p.Status, &p.CriadoEm, &p.AtualizadoEm)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}
