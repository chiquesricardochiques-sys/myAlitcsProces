package tarefas

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrRegistroNaoEncontrado = errors.New("registro não encontrado")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// =========================================================
// PROCESSO
// =========================================================

func (r *Repository) ProcessoExiste(ctx context.Context, processoID int64) (bool, error) {
	var id int64

	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM processos WHERE id = ?`,
		processoID,
	).Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

// =========================================================
// TAREFAS
// =========================================================

func (r *Repository) InsertTarefa(ctx context.Context, in TarefaInput) (int64, error) {
	var prazo any

	if in.Prazo != "" {
		prazo = in.Prazo
	}

	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tarefas
			(processo_id, nome, descricao, status, prioridade, prazo, ordem)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.ProcessoID,
		in.Nome,
		in.Descricao,
		in.Status,
		in.Prioridade,
		prazo,
		in.Ordem,
	)

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) UpdateTarefa(ctx context.Context, id int64, in TarefaInput) (bool, error) {
	var prazo any

	if in.Prazo != "" {
		prazo = in.Prazo
	}

	res, err := r.db.ExecContext(ctx,
		`UPDATE tarefas
		 SET nome = ?,
		     descricao = ?,
		     status = ?,
		     prioridade = ?,
		     prazo = ?,
		     ordem = ?,
		     concluida_em = CASE
		         WHEN ? = 'concluida'
		         THEN COALESCE(concluida_em, CURRENT_TIMESTAMP)
		         ELSE NULL
		     END
		 WHERE id = ?`,
		in.Nome,
		in.Descricao,
		in.Status,
		in.Prioridade,
		prazo,
		in.Ordem,
		in.Status,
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

	var exists int

	err = r.db.QueryRowContext(ctx,
		`SELECT 1 FROM tarefas WHERE id = ?`,
		id,
	).Scan(&exists)

	if err == sql.ErrNoRows {
		return false, nil
	}

	return err == nil, err
}

func (r *Repository) DeleteTarefa(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM tarefas WHERE id = ?`,
		id,
	)

	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrRegistroNaoEncontrado
	}

	return nil
}

func (r *Repository) GetTarefa(ctx context.Context, id int64) (*Tarefa, error) {
	var t Tarefa
	var prazo sql.NullString
	var concluida sql.NullTime

	err := r.db.QueryRowContext(ctx,
		`SELECT id, processo_id, nome, COALESCE(descricao, ''),
		        status, prioridade, prazo, concluida_em,
		        ordem, criado_em, atualizado_em
		 FROM tarefas
		 WHERE id = ?`,
		id,
	).Scan(
		&t.ID,
		&t.ProcessoID,
		&t.Nome,
		&t.Descricao,
		&t.Status,
		&t.Prioridade,
		&prazo,
		&concluida,
		&t.Ordem,
		&t.CriadoEm,
		&t.AtualizadoEm,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	if prazo.Valid {
		t.Prazo = &prazo.String
	}

	if concluida.Valid {
		t.ConcluidaEm = &concluida.Time
	}

	return &t, nil
}

func (r *Repository) ListTarefas(ctx context.Context, processoID int64) ([]Tarefa, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, processo_id, nome, COALESCE(descricao, ''),
		        status, prioridade, prazo, concluida_em,
		        ordem, criado_em, atualizado_em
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
		    ordem ASC, id ASC`,
		processoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	list := []Tarefa{}

	for rows.Next() {
		var t Tarefa
		var prazo sql.NullString
		var concluida sql.NullTime

		err := rows.Scan(
			&t.ID,
			&t.ProcessoID,
			&t.Nome,
			&t.Descricao,
			&t.Status,
			&t.Prioridade,
			&prazo,
			&concluida,
			&t.Ordem,
			&t.CriadoEm,
			&t.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		if prazo.Valid {
			t.Prazo = &prazo.String
		}

		if concluida.Valid {
			t.ConcluidaEm = &concluida.Time
		}

		list = append(list, t)
	}

	return list, rows.Err()
}

// =========================================================
// RECURSOS
// =========================================================

func (r *Repository) InsertRecurso(ctx context.Context, in RecursoInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO recursos
			(processo_id, nome, descricao, tipo, link, observacao, ordem, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		in.ProcessoID,
		in.Nome,
		in.Descricao,
		in.Tipo,
		in.Link,
		in.Observacao,
		in.Ordem,
		in.Status,
	)

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) UpdateRecurso(ctx context.Context, id int64, in RecursoInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE recursos
		 SET nome = ?, descricao = ?, tipo = ?, link = ?,
		     observacao = ?, ordem = ?, status = ?
		 WHERE id = ?`,
		in.Nome,
		in.Descricao,
		in.Tipo,
		in.Link,
		in.Observacao,
		in.Ordem,
		in.Status,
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

	var exists int

	err = r.db.QueryRowContext(ctx,
		`SELECT 1 FROM recursos WHERE id = ?`,
		id,
	).Scan(&exists)

	if err == sql.ErrNoRows {
		return false, nil
	}

	return err == nil, err
}

func (r *Repository) DeleteRecurso(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM recursos WHERE id = ?`,
		id,
	)

	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrRegistroNaoEncontrado
	}

	return nil
}

func (r *Repository) GetRecurso(ctx context.Context, id int64) (*Recurso, error) {
	var item Recurso

	err := r.db.QueryRowContext(ctx,
		`SELECT id, processo_id, nome, COALESCE(descricao, ''),
		        tipo, COALESCE(link, ''), COALESCE(observacao, ''),
		        ordem, status, criado_em, atualizado_em
		 FROM recursos
		 WHERE id = ?`,
		id,
	).Scan(
		&item.ID,
		&item.ProcessoID,
		&item.Nome,
		&item.Descricao,
		&item.Tipo,
		&item.Link,
		&item.Observacao,
		&item.Ordem,
		&item.Status,
		&item.CriadoEm,
		&item.AtualizadoEm,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *Repository) ListRecursos(ctx context.Context, processoID int64) ([]Recurso, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, processo_id, nome, COALESCE(descricao, ''),
		        tipo, COALESCE(link, ''), COALESCE(observacao, ''),
		        ordem, status, criado_em, atualizado_em
		 FROM recursos
		 WHERE processo_id = ?
		 ORDER BY ordem ASC, id ASC`,
		processoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	list := []Recurso{}

	for rows.Next() {
		var item Recurso

		err := rows.Scan(
			&item.ID,
			&item.ProcessoID,
			&item.Nome,
			&item.Descricao,
			&item.Tipo,
			&item.Link,
			&item.Observacao,
			&item.Ordem,
			&item.Status,
			&item.CriadoEm,
			&item.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, item)
	}

	return list, rows.Err()
}

// =========================================================
// DICAS
// =========================================================

func (r *Repository) InsertDica(ctx context.Context, in DicaInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO dicas
			(processo_id, titulo, conteudo, ordem, status)
		 VALUES (?, ?, ?, ?, ?)`,
		in.ProcessoID,
		in.Titulo,
		in.Conteudo,
		in.Ordem,
		in.Status,
	)

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) UpdateDica(ctx context.Context, id int64, in DicaInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE dicas
		 SET titulo = ?, conteudo = ?, ordem = ?, status = ?
		 WHERE id = ?`,
		in.Titulo,
		in.Conteudo,
		in.Ordem,
		in.Status,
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

	var exists int

	err = r.db.QueryRowContext(ctx,
		`SELECT 1 FROM dicas WHERE id = ?`,
		id,
	).Scan(&exists)

	if err == sql.ErrNoRows {
		return false, nil
	}

	return err == nil, err
}

func (r *Repository) DeleteDica(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM dicas WHERE id = ?`,
		id,
	)

	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrRegistroNaoEncontrado
	}

	return nil
}

func (r *Repository) GetDica(ctx context.Context, id int64) (*Dica, error) {
	var item Dica

	err := r.db.QueryRowContext(ctx,
		`SELECT id, processo_id, titulo, conteudo, ordem, status,
		        criado_em, atualizado_em
		 FROM dicas
		 WHERE id = ?`,
		id,
	).Scan(
		&item.ID,
		&item.ProcessoID,
		&item.Titulo,
		&item.Conteudo,
		&item.Ordem,
		&item.Status,
		&item.CriadoEm,
		&item.AtualizadoEm,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *Repository) ListDicas(ctx context.Context, processoID int64) ([]Dica, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, processo_id, titulo, conteudo, ordem, status,
		        criado_em, atualizado_em
		 FROM dicas
		 WHERE processo_id = ?
		 ORDER BY ordem ASC, id ASC`,
		processoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	list := []Dica{}

	for rows.Next() {
		var item Dica

		err := rows.Scan(
			&item.ID,
			&item.ProcessoID,
			&item.Titulo,
			&item.Conteudo,
			&item.Ordem,
			&item.Status,
			&item.CriadoEm,
			&item.AtualizadoEm,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, item)
	}

	return list, rows.Err()
}

// =========================================================
// AVALIAÇÕES
// =========================================================

func parseDataAvaliacao(valor string) (time.Time, error) {
	if valor == "" {
		return time.Now(), nil
	}

	data, err := time.Parse("2006-01-02 15:04:05", valor)
	if err == nil {
		return data, nil
	}

	data, err = time.Parse("2006-01-02", valor)
	if err == nil {
		return data, nil
	}

	return time.Time{}, ErrDataAvaliacaoInvalida
}

func (r *Repository) InsertAvaliacao(ctx context.Context, in AvaliacaoInput) (int64, error) {
	data, err := parseDataAvaliacao(in.DataAvaliacao)
	if err != nil {
		return 0, err
	}

	res, err := r.db.ExecContext(ctx,
		`INSERT INTO avaliacoes_processos
			(processo_id, analise, pontos_positivos, dificuldades,
			 melhorias, proximos_passos, data_avaliacao)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.ProcessoID,
		in.Analise,
		in.PontosPositivos,
		in.Dificuldades,
		in.Melhorias,
		in.ProximosPassos,
		data,
	)

	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) UpdateAvaliacao(ctx context.Context, id int64, in AvaliacaoInput) (bool, error) {
	data, err := parseDataAvaliacao(in.DataAvaliacao)
	if err != nil {
		return false, err
	}

	res, err := r.db.ExecContext(ctx,
		`UPDATE avaliacoes_processos
		 SET analise = ?, pontos_positivos = ?, dificuldades = ?,
		     melhorias = ?, proximos_passos = ?, data_avaliacao = ?
		 WHERE id = ?`,
		in.Analise,
		in.PontosPositivos,
		in.Dificuldades,
		in.Melhorias,
		in.ProximosPassos,
		data,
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

	var exists int

	err = r.db.QueryRowContext(ctx,
		`SELECT 1 FROM avaliacoes_processos WHERE id = ?`,
		id,
	).Scan(&exists)

	if err == sql.ErrNoRows {
		return false, nil
	}

	return err == nil, err
}

func (r *Repository) DeleteAvaliacao(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM avaliacoes_processos WHERE id = ?`,
		id,
	)

	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrRegistroNaoEncontrado
	}

	return nil
}

func (r *Repository) GetAvaliacao(ctx context.Context, id int64) (*Avaliacao, error) {
	var item Avaliacao

	err := r.db.QueryRowContext(ctx,
		`SELECT id, processo_id, analise,
		        COALESCE(pontos_positivos, ''),
		        COALESCE(dificuldades, ''),
		        COALESCE(melhorias, ''),
		        COALESCE(proximos_passos, ''),
		        data_avaliacao, criado_em
		 FROM avaliacoes_processos
		 WHERE id = ?`,
		id,
	).Scan(
		&item.ID,
		&item.ProcessoID,
		&item.Analise,
		&item.PontosPositivos,
		&item.Dificuldades,
		&item.Melhorias,
		&item.ProximosPassos,
		&item.DataAvaliacao,
		&item.CriadoEm,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *Repository) ListAvaliacoes(ctx context.Context, processoID int64) ([]Avaliacao, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, processo_id, analise,
		        COALESCE(pontos_positivos, ''),
		        COALESCE(dificuldades, ''),
		        COALESCE(melhorias, ''),
		        COALESCE(proximos_passos, ''),
		        data_avaliacao, criado_em
		 FROM avaliacoes_processos
		 WHERE processo_id = ?
		 ORDER BY data_avaliacao DESC, id DESC`,
		processoID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	list := []Avaliacao{}

	for rows.Next() {
		var item Avaliacao

		err := rows.Scan(
			&item.ID,
			&item.ProcessoID,
			&item.Analise,
			&item.PontosPositivos,
			&item.Dificuldades,
			&item.Melhorias,
			&item.ProximosPassos,
			&item.DataAvaliacao,
			&item.CriadoEm,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, item)
	}

	return list, rows.Err()
}