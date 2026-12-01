package weeklyschedule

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

// Listar devolve os horários ATIVOS da grade, ordenados por dia e hora.
// projetoID > 0 filtra por projeto. dia > 0 filtra por dia da semana (1 a 7).
func (r *Repository) Listar(ctx context.Context, projetoID int64, dia int) ([]Item, error) {
	query := `
		SELECT g.id, g.projeto_id, proj.nome, g.processo_id, proc.nome,
		       COALESCE(proc.descricao, ''), proc.classificacao, proc.ordem,
		       g.dia_semana,
		       TIME_FORMAT(g.hora_inicio, '%H:%i'), TIME_FORMAT(g.hora_fim, '%H:%i'),
		       g.duracao_minutos
		FROM programacao_semanal g
		JOIN projetos  proj ON proj.id = g.projeto_id
		JOIN processos proc ON proc.id = g.processo_id
		WHERE g.status = 'ativo'`
	args := []any{}

	if projetoID > 0 {
		query += ` AND g.projeto_id = ?`
		args = append(args, projetoID)
	}
	if dia > 0 {
		query += ` AND g.dia_semana = ?`
		args = append(args, dia)
	}
	query += ` ORDER BY g.dia_semana ASC, g.hora_inicio ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	itens := []Item{}
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.ProjetoID, &it.ProjetoNome, &it.ProcessoID, &it.ProcessoNome,
			&it.ProcessoDescricao, &it.Classificacao, &it.Ordem,
			&it.DiaSemana, &it.HoraInicio, &it.HoraFim, &it.DuracaoMinutos); err != nil {
			return nil, err
		}
		it.DiaNome = nomesDia[it.DiaSemana]
		itens = append(itens, it)
	}
	return itens, rows.Err()
}