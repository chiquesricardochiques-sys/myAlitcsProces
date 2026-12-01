
package processos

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

// ProjetoExiste verifica se o projeto existe.
func (r *Repository) ProjetoExiste(ctx context.Context, projetoID int64) (bool, error) {
	var x int

	err := r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM projetos WHERE id = ?`,
		projetoID,
	).Scan(&x)

	if err == sql.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

// Insert cria um novo processo.
func (r *Repository) Insert(ctx context.Context, in ProcessoInput) (int64, error) {
	res, err := r.db.ExecContext(
		ctx,
		`INSERT INTO processos
			(projeto_id, nome, descricao, classificacao, status, ordem)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		in.ProjetoID,
		in.Nome,
		in.Descricao,
		in.Classificacao,
		in.Status,
		in.Ordem,
	)

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

// Update atualiza um processo.
// O projeto_id não é alterado.
func (r *Repository) Update(ctx context.Context, id int64, in ProcessoInput) (bool, error) {
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE processos
		 SET nome = ?,
		     descricao = ?,
		     classificacao = ?,
		     status = ?,
		     ordem = ?
		 WHERE id = ?`,
		in.Nome,
		in.Descricao,
		in.Classificacao,
		in.Status,
		in.Ordem,
		id,
	)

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

	// O MySQL pode retornar zero se os dados não mudaram.
	var x int
	err = r.db.QueryRowContext(
		ctx,
		`SELECT 1 FROM processos WHERE id = ?`,
		id,
	).Scan(&x)

	if err == sql.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

// ListAll lista processos.
// projetoID = 0 lista todos.
func (r *Repository) ListAll(ctx context.Context, projetoID int64) ([]Processo, error) {
	query := `
		SELECT
			id,
			projeto_id,
			nome,
			COALESCE(descricao, ''),
			classificacao,
			status,
			ordem,
			criado_em,
			atualizado_em
		FROM processos
	`

	args := []any{}

	if projetoID > 0 {
		query += ` WHERE projeto_id = ?`
		args = append(args, projetoID)
	}

	query += ` ORDER BY ordem ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Processo{}

	for rows.Next() {
		var p Processo

		err := rows.Scan(
			&p.ID,
			&p.ProjetoID,
			&p.Nome,
			&p.Descricao,
			&p.Classificacao,
			&p.Status,
			&p.Ordem,
			&p.CriadoEm,
			&p.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, p)
	}

	return list, rows.Err()
}

// GetByID busca um processo pelo ID.
func (r *Repository) GetByID(ctx context.Context, id int64) (*Processo, error) {
	var p Processo

	err := r.db.QueryRowContext(
		ctx,
		`SELECT
			id,
			projeto_id,
			nome,
			COALESCE(descricao, ''),
			classificacao,
			status,
			ordem,
			criado_em,
			atualizado_em
		 FROM processos
		 WHERE id = ?`,
		id,
	).Scan(
		&p.ID,
		&p.ProjetoID,
		&p.Nome,
		&p.Descricao,
		&p.Classificacao,
		&p.Status,
		&p.Ordem,
		&p.CriadoEm,
		&p.AtualizadoEm,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &p, nil
}
