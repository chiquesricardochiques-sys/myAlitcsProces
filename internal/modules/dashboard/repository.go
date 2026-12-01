package dashboard

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

// ======================================================
// RESUMO
// ======================================================

func (r *Repository) GetResumo(ctx context.Context) (Resumo, error) {
	var resumo Resumo

	query := `
		SELECT
			(SELECT COUNT(*) FROM projetos),
			(SELECT COUNT(*) FROM projetos WHERE status = 'ativo'),
			(SELECT COUNT(*) FROM processos),
			(SELECT COUNT(*) FROM tarefas),
			(SELECT COUNT(*) FROM tarefas WHERE status = 'pendente'),
			(SELECT COUNT(*) FROM tarefas WHERE status = 'em_andamento'),
			(SELECT COUNT(*) FROM tarefas WHERE status = 'concluida'),
			(
				SELECT COUNT(*)
				FROM tarefas
				WHERE prazo IS NOT NULL
				  AND prazo < CURDATE()
				  AND status IN ('pendente', 'em_andamento')
			),
			(
				SELECT CAST(COALESCE(SUM(duracao_minutos), 0) AS SIGNED)
				FROM programacao_semanal
				WHERE status = 'ativo'
			)
	`

	err := r.db.QueryRowContext(ctx, query).Scan(
		&resumo.TotalProjetos,
		&resumo.ProjetosAtivos,
		&resumo.TotalProcessos,
		&resumo.TotalTarefas,
		&resumo.TarefasPendentes,
		&resumo.TarefasAndamento,
		&resumo.TarefasConcluidas,
		&resumo.TarefasAtrasadas,
		&resumo.MinutosProgramados,
	)

	if err != nil {
		return Resumo{}, err
	}

	return resumo, nil
}

// ======================================================
// PROJETOS
// ======================================================

func (r *Repository) GetProjetos(ctx context.Context) ([]ProjetoDashboard, error) {
	// A soma de minutos fica em subquery separada para o JOIN
	// de processos/tarefas não multiplicar as linhas.
	query := `
		SELECT
			p.id,
			p.nome,
			COALESCE(p.descricao, ''),
			p.status,
			COUNT(DISTINCT pr.id),
			COUNT(t.id),
			COUNT(CASE WHEN t.status = 'concluida' THEN t.id END),
			(
				SELECT CAST(COALESCE(SUM(ps.duracao_minutos), 0) AS SIGNED)
				FROM programacao_semanal ps
				WHERE ps.projeto_id = p.id
				  AND ps.status = 'ativo'
			)
		FROM projetos p
		LEFT JOIN processos pr ON pr.projeto_id = p.id
		LEFT JOIN tarefas t ON t.processo_id = pr.id
		GROUP BY p.id, p.nome, p.descricao, p.status
		ORDER BY p.id DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projetos := make([]ProjetoDashboard, 0)

	for rows.Next() {
		var projeto ProjetoDashboard

		err := rows.Scan(
			&projeto.ID,
			&projeto.Nome,
			&projeto.Descricao,
			&projeto.Status,
			&projeto.TotalProcessos,
			&projeto.TotalTarefas,
			&projeto.TarefasConcluidas,
			&projeto.MinutosProgramados,
		)

		if err != nil {
			return nil, err
		}

		projetos = append(projetos, projeto)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projetos, nil
}

// ======================================================
// SEMANA
// ======================================================

func (r *Repository) GetSemana(ctx context.Context) ([]ProgramacaoDashboard, error) {
	query := `
		SELECT
			ps.id,
			ps.projeto_id,
			p.nome,
			ps.processo_id,
			pr.nome,
			ps.dia_semana,
			TIME_FORMAT(ps.hora_inicio, '%H:%i'),
			TIME_FORMAT(ps.hora_fim, '%H:%i'),
			ps.duracao_minutos,
			ps.status
		FROM programacao_semanal ps

		INNER JOIN projetos p
			ON p.id = ps.projeto_id

		INNER JOIN processos pr
			ON pr.id = ps.processo_id

		WHERE ps.status = 'ativo'

		ORDER BY ps.dia_semana, ps.hora_inicio
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	programacoes := make([]ProgramacaoDashboard, 0)

	for rows.Next() {
		var programacao ProgramacaoDashboard

		err := rows.Scan(
			&programacao.ID,
			&programacao.ProjetoID,
			&programacao.ProjetoNome,
			&programacao.ProcessoID,
			&programacao.ProcessoNome,
			&programacao.DiaSemana,
			&programacao.HoraInicio,
			&programacao.HoraFim,
			&programacao.Duracao,
			&programacao.Status,
		)

		if err != nil {
			return nil, err
		}

		programacoes = append(programacoes, programacao)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return programacoes, nil
}