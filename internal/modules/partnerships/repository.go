package partnerships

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

const tabela = "parcerias"

const colunas = `id, COALESCE(nome, ''), tipo_pessoa, COALESCE(contexto, ''), COALESCE(descricao, ''), COALESCE(objetivo, ''), COALESCE(resultado_esperado, ''), COALESCE(email, ''), COALESCE(telefone, ''), status, DATE_FORMAT(data_inicio, '%Y-%m-%d'), DATE_FORMAT(data_fim, '%Y-%m-%d'), criado_em, atualizado_em`

// Colunas permitidas como filtro na listagem (?coluna=valor).
var colunasFiltraveis = []string{"tipo_pessoa", "contexto", "status"}

type scanner interface {
	Scan(dest ...any) error
}

func escanear(sc scanner) (Parceria, error) {
	var p Parceria
	var tDataInicio sql.NullString
	var tDataFim sql.NullString
	if err := sc.Scan(&p.ID, &p.Nome, &p.TipoPessoa, &p.Contexto, &p.Descricao, &p.Objetivo, &p.ResultadoEsperado, &p.Email, &p.Telefone, &p.Status, &tDataInicio, &tDataFim, &p.CriadoEm, &p.AtualizadoEm); err != nil {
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
	return p, nil
}

func (r *Repository) Insert(ctx context.Context, in ParceriaInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO parcerias (nome, tipo_pessoa, contexto, descricao, objetivo, resultado_esperado, email, telefone, status, data_inicio, data_fim) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Nome, in.TipoPessoa, in.Contexto, in.Descricao, in.Objetivo, in.ResultadoEsperado, in.Email, in.Telefone, in.Status, in.DataInicio, in.DataFim)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in ParceriaInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE parcerias SET nome = ?, tipo_pessoa = ?, contexto = ?, descricao = ?, objetivo = ?, resultado_esperado = ?, email = ?, telefone = ?, status = ?, data_inicio = ?, data_fim = ? WHERE id = ?`,
		in.Nome, in.TipoPessoa, in.Contexto, in.Descricao, in.Objetivo, in.ResultadoEsperado, in.Email, in.Telefone, in.Status, in.DataInicio, in.DataFim, id)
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
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM parcerias WHERE id = ?`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context, filtros map[string]string) ([]Parceria, error) {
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
	list := []Parceria{}
	for rows.Next() {
		p, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Parceria, error) {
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
