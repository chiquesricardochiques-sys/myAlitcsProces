
package programacao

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

const selectBase = `
	SELECT g.id, g.projeto_id, proj.nome, g.processo_id, proc.nome,
	       g.dia_semana,
	       TIME_FORMAT(g.hora_inicio, '%H:%i'), TIME_FORMAT(g.hora_fim, '%H:%i'),
	       g.duracao_minutos, g.status, g.criado_em, g.atualizado_em
	FROM programacao_semanal g
	JOIN projetos proj ON proj.id = g.projeto_id
	JOIN processos proc ON proc.id = g.processo_id`

type scanner interface {
	Scan(dest ...any) error
}

func scanProgramacao(s scanner) (Programacao, error) {
	var p Programacao
	err := s.Scan(
		&p.ID,
		&p.ProjetoID,
		&p.ProjetoNome,
		&p.ProcessoID,
		&p.ProcessoNome,
		&p.DiaSemana,
		&p.HoraInicio,
		&p.HoraFim,
		&p.DuracaoMinutos,
		&p.Status,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	p.DiaNome = nomesDia[p.DiaSemana]
	return p, err
}

// querier é satisfeito por *sql.DB e por *sql.Tx.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func listar(ctx context.Context, q querier, query string, args ...any) ([]Programacao, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Programacao{}
	for rows.Next() {
		p, err := scanProgramacao(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// buscarConflitos aplica a regra:
// existente.Inicio < novo.Fim && existente.Fim > novo.Inicio
// Só blocos ativos ocupam a grade. Horários consecutivos não colidem.
func buscarConflitos(ctx context.Context, q querier, dia int, inicio, fim string, ignorarID int64) ([]Programacao, error) {
	query := selectBase + `
		WHERE g.dia_semana = ? AND g.status = 'ativo'
		  AND g.hora_inicio < ? AND g.hora_fim > ?`
	args := []any{dia, fim, inicio}

	if ignorarID > 0 {
		query += ` AND g.id <> ?`
		args = append(args, ignorarID)
	}
	query += ` ORDER BY g.hora_inicio ASC`

	return listar(ctx, q, query, args...)
}

// travarDia trava os blocos do dia dentro da transação.
func travarDia(ctx context.Context, tx *sql.Tx, dia int) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id FROM programacao_semanal WHERE dia_semana = ? FOR UPDATE`, dia)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
	}
	return rows.Err()
}

func (r *Repository) ProjetoExiste(ctx context.Context, projetoID int64) (bool, error) {
	var x int
	err := r.db.QueryRowContext(ctx,
		`SELECT 1 FROM projetos WHERE id = ?`, projetoID).Scan(&x)

	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// ProcessoDoProjeto confere se o processo existe e pertence ao projeto.
func (r *Repository) ProcessoDoProjeto(ctx context.Context, processoID, projetoID int64) (bool, error) {
	var x int
	err := r.db.QueryRowContext(ctx,
		`SELECT 1 FROM processos WHERE id = ? AND projeto_id = ?`,
		processoID, projetoID,
	).Scan(&x)

	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// Conflitos consulta quem já ocupa aquele intervalo.
func (r *Repository) Conflitos(ctx context.Context, dia int, inicio, fim string, ignorarID int64) ([]Programacao, error) {
	return buscarConflitos(ctx, r.db, dia, inicio, fim, ignorarID)
}

// Criar grava o bloco se não houver conflito.
func (r *Repository) Criar(ctx context.Context, b bloco) (int64, []Programacao, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()

	if err := travarDia(ctx, tx, b.DiaSemana); err != nil {
		return 0, nil, err
	}

	if b.Status == StatusAtivo {
		conflitos, err := buscarConflitos(ctx, tx, b.DiaSemana, b.Inicio, b.Fim, 0)
		if err != nil {
			return 0, nil, err
		}
		if len(conflitos) > 0 {
			return 0, conflitos, nil
		}
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO programacao_semanal
			(projeto_id, processo_id, dia_semana, hora_inicio, hora_fim, duracao_minutos, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		b.ProjetoID, b.ProcessoID, b.DiaSemana, b.Inicio, b.Fim, b.Duracao, b.Status,
	)
	if err != nil {
		return 0, nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, nil, err
	}

	if err := tx.Commit(); err != nil {
		return 0, nil, err
	}
	return id, nil, nil
}

// Atualizar muda dia, horário, duração e status do bloco.
func (r *Repository) Atualizar(ctx context.Context, id int64, b bloco) (bool, []Programacao, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, nil, err
	}
	defer tx.Rollback()

	var x int
	err = tx.QueryRowContext(ctx,
		`SELECT 1 FROM programacao_semanal WHERE id = ? FOR UPDATE`, id,
	).Scan(&x)

	if err == sql.ErrNoRows {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, err
	}

	if err := travarDia(ctx, tx, b.DiaSemana); err != nil {
		return false, nil, err
	}

	if b.Status == StatusAtivo {
		conflitos, err := buscarConflitos(ctx, tx, b.DiaSemana, b.Inicio, b.Fim, id)
		if err != nil {
			return false, nil, err
		}
		if len(conflitos) > 0 {
			return true, conflitos, nil
		}
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE programacao_semanal
		 SET dia_semana = ?, hora_inicio = ?, hora_fim = ?, duracao_minutos = ?, status = ?
		 WHERE id = ?`,
		b.DiaSemana, b.Inicio, b.Fim, b.Duracao, b.Status, id,
	)
	if err != nil {
		return false, nil, err
	}

	if err := tx.Commit(); err != nil {
		return false, nil, err
	}
	return true, nil, nil
}

// ListAll devolve a grade global, com filtros opcionais.
func (r *Repository) ListAll(ctx context.Context, f Filtro) ([]Programacao, error) {
	query := selectBase
	conds := []string{}
	args := []any{}

	if f.ProjetoID > 0 {
		conds = append(conds, "g.projeto_id = ?")
		args = append(args, f.ProjetoID)
	}
	if f.ProcessoID > 0 {
		conds = append(conds, "g.processo_id = ?")
		args = append(args, f.ProcessoID)
	}
	if f.DiaSemana > 0 {
		conds = append(conds, "g.dia_semana = ?")
		args = append(args, f.DiaSemana)
	}

	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY g.dia_semana ASC, g.hora_inicio ASC"

	return listar(ctx, r.db, query, args...)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Programacao, error) {
	row := r.db.QueryRowContext(ctx, selectBase+` WHERE g.id = ?`, id)

	p, err := scanProgramacao(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM programacao_semanal WHERE id = ?`, id,
	)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
