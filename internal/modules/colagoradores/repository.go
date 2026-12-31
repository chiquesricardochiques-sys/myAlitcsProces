package colaboradores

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

// =====================================================
// COLABORADORES
// =====================================================

const selectColaborador = `
	SELECT
		c.id, c.nome, c.descricao, c.local_atuacao, c.sexo, c.cor_energia,
		c.objetivo, c.status,
		(SELECT COUNT(*) FROM colaboradores_analises a WHERE a.colaborador_id = c.id),
		(SELECT COUNT(*) FROM colaboradores_relacoes r
			WHERE r.colaborador_id = c.id AND r.status = 'ativo'),
		DATE_FORMAT(c.criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(c.atualizado_em, '%Y-%m-%d %H:%i:%s')
	FROM colaboradores c
`

func scanColaborador(row scanner) (*Colaborador, error) {
	var c Colaborador
	var descricao, local, sexo, cor, objetivo sql.NullString

	err := row.Scan(
		&c.ID, &c.Nome, &descricao, &local, &sexo, &cor, &objetivo, &c.Status,
		&c.TotalAnalises, &c.TotalRelacoesAtivas, &c.CriadoEm, &c.AtualizadoEm,
	)
	if err != nil {
		return nil, err
	}

	c.Descricao = textoPtr(descricao)
	c.LocalAtuacao = textoPtr(local)
	c.Sexo = textoPtr(sexo)
	c.CorEnergia = textoPtr(cor)
	c.Objetivo = textoPtr(objetivo)
	return &c, nil
}

func (r *Repository) ListarColaboradores(ctx context.Context, f FiltrosColaborador) ([]Colaborador, error) {
	query := selectColaborador + ` WHERE 1 = 1`
	args := []any{}

	if f.Status != "" {
		query += ` AND c.status = ?`
		args = append(args, f.Status)
	}

	if f.Busca != "" {
		query += ` AND (c.nome LIKE ? OR c.local_atuacao LIKE ? OR c.objetivo LIKE ?)`
		busca := "%" + f.Busca + "%"
		args = append(args, busca, busca, busca)
	}

	query += ` ORDER BY c.nome ASC, c.id ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Colaborador, 0)

	for rows.Next() {
		c, err := scanColaborador(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *c)
	}

	return resultado, rows.Err()
}

func (r *Repository) BuscarColaborador(ctx context.Context, id int64) (*Colaborador, error) {
	c, err := scanColaborador(r.db.QueryRowContext(ctx, selectColaborador+` WHERE c.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrColaboradorNaoEncontrado)
	}
	return c, nil
}

func (r *Repository) ColaboradorExiste(ctx context.Context, id int64) (bool, error) {
	var existe bool

	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM colaboradores WHERE id = ?)`, id,
	).Scan(&existe)

	return existe, err
}

func (r *Repository) CriarColaborador(ctx context.Context, in ColaboradorInput, status string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO colaboradores (
			nome, descricao, local_atuacao, sexo, cor_energia, objetivo, status
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, in.Nome, in.Descricao, in.LocalAtuacao, in.Sexo, in.CorEnergia, in.Objetivo, status)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) AtualizarColaborador(ctx context.Context, id int64, in ColaboradorInput, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE colaboradores
		SET nome = ?, descricao = ?, local_atuacao = ?, sexo = ?,
		    cor_energia = ?, objetivo = ?, status = ?
		WHERE id = ?
	`, in.Nome, in.Descricao, in.LocalAtuacao, in.Sexo, in.CorEnergia, in.Objetivo, status, id)
	return err
}

// ExcluirColaborador apaga análises, vínculos e o colaborador na mesma transação.
func (r *Repository) ExcluirColaborador(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM colaboradores_analises WHERE colaborador_id = ?`, id); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM colaboradores_relacoes WHERE colaborador_id = ?`, id); err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM colaboradores WHERE id = ?`, id)
	if err != nil {
		return err
	}

	linhas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if linhas == 0 {
		return ErrColaboradorNaoEncontrado
	}

	return tx.Commit()
}

// =====================================================
// ANÁLISES
// =====================================================

const selectAnalise = `
	SELECT
		a.id, a.colaborador_id, c.nome,
		DATE_FORMAT(a.data_hora, '%Y-%m-%d %H:%i:%s'),
		a.descricao, a.atividade, a.desempenho, a.resultado,
		a.dificuldades, a.observacoes,
		DATE_FORMAT(a.criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(a.atualizado_em, '%Y-%m-%d %H:%i:%s')
	FROM colaboradores_analises a
	INNER JOIN colaboradores c ON c.id = a.colaborador_id
`

func scanAnalise(row scanner) (*Analise, error) {
	var a Analise
	var atividade, desempenho, resultado, dificuldades, observacoes sql.NullString

	err := row.Scan(
		&a.ID, &a.ColaboradorID, &a.ColaboradorNome, &a.DataHora,
		&a.Descricao, &atividade, &desempenho, &resultado,
		&dificuldades, &observacoes, &a.CriadoEm, &a.AtualizadoEm,
	)
	if err != nil {
		return nil, err
	}

	a.Atividade = textoPtr(atividade)
	a.Desempenho = textoPtr(desempenho)
	a.Resultado = textoPtr(resultado)
	a.Dificuldades = textoPtr(dificuldades)
	a.Observacoes = textoPtr(observacoes)
	return &a, nil
}

func (r *Repository) CriarAnalise(ctx context.Context, colaboradorID int64, c AnaliseCampos) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO colaboradores_analises (
			colaborador_id, data_hora, descricao, atividade, desempenho,
			resultado, dificuldades, observacoes
		) VALUES (?, COALESCE(CAST(? AS DATETIME), NOW()), ?, ?, ?, ?, ?, ?)
	`,
		colaboradorID, c.DataHora, c.Descricao, c.Atividade, c.Desempenho,
		c.Resultado, c.Dificuldades, c.Observacoes,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) BuscarAnalise(ctx context.Context, id int64) (*Analise, error) {
	a, err := scanAnalise(r.db.QueryRowContext(ctx, selectAnalise+` WHERE a.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrAnaliseNaoEncontrada)
	}
	return a, nil
}

func (r *Repository) ListarAnalises(ctx context.Context, f FiltrosAnalise) ([]Analise, error) {
	query := selectAnalise + ` WHERE 1 = 1`
	args := []any{}

	if f.ColaboradorID > 0 {
		query += ` AND a.colaborador_id = ?`
		args = append(args, f.ColaboradorID)
	}

	if f.Busca != "" {
		query += ` AND (a.descricao LIKE ? OR a.atividade LIKE ? OR a.resultado LIKE ?)`
		busca := "%" + f.Busca + "%"
		args = append(args, busca, busca, busca)
	}

	query += ` ORDER BY a.data_hora DESC, a.id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Analise, 0)

	for rows.Next() {
		a, err := scanAnalise(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *a)
	}

	return resultado, rows.Err()
}

func (r *Repository) AtualizarAnalise(ctx context.Context, id int64, c AnaliseCampos) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE colaboradores_analises
		SET
			data_hora = COALESCE(CAST(? AS DATETIME), data_hora),
			descricao = ?, atividade = ?, desempenho = ?,
			resultado = ?, dificuldades = ?, observacoes = ?
		WHERE id = ?
	`,
		c.DataHora, c.Descricao, c.Atividade, c.Desempenho,
		c.Resultado, c.Dificuldades, c.Observacoes, id,
	)
	return err
}

func (r *Repository) ExcluirAnalise(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM colaboradores_analises WHERE id = ?`, id)
	return err
}

// =====================================================
// RELAÇÕES
// =====================================================

// O vínculo guarda só o destino escolhido (projeto, processo OU tarefa).
// Os "pais" são descobertos pelos JOINs, então a API sempre devolve
// projeto_id/processo_id/tarefa_id completos, qualquer que seja o nível.
const (
	exprProjeto  = `COALESCE(r.projeto_id, pc.projeto_id, pt.projeto_id)`
	exprProcesso = `COALESCE(r.processo_id, t.processo_id)`
	exprNivel    = `CASE
		WHEN r.tarefa_id IS NOT NULL THEN 'tarefa'
		WHEN r.processo_id IS NOT NULL THEN 'processo'
		ELSE 'projeto'
	END`

	selectRelacao = `
	SELECT
		r.id, r.colaborador_id, c.nome,
		` + exprProjeto + `,
		` + exprProcesso + `,
		r.tarefa_id,
		` + exprNivel + `,
		r.funcao, r.descricao,
		DATE_FORMAT(r.data_inicio, '%Y-%m-%d'),
		DATE_FORMAT(r.data_fim, '%Y-%m-%d'),
		r.status,
		DATE_FORMAT(r.criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(r.atualizado_em, '%Y-%m-%d %H:%i:%s'),
		COALESCE(pj.nome, pjd.nome, ''),
		COALESCE(pc.nome, pt.nome),
		t.nome
	FROM colaboradores_relacoes r
	INNER JOIN colaboradores c ON c.id  = r.colaborador_id
	LEFT  JOIN projetos pj     ON pj.id = r.projeto_id
	LEFT  JOIN processos pc    ON pc.id = r.processo_id
	LEFT  JOIN tarefas t       ON t.id  = r.tarefa_id
	LEFT  JOIN processos pt    ON pt.id = t.processo_id
	LEFT  JOIN projetos pjd    ON pjd.id = COALESCE(pc.projeto_id, pt.projeto_id)
`
)

func scanRelacao(row scanner) (*Relacao, error) {
	var v Relacao
	var projetoID, processoID, tarefaID sql.NullInt64
	var funcao, descricao, dataInicio, dataFim, processoNome, tarefaNome sql.NullString

	err := row.Scan(
		&v.ID, &v.ColaboradorID, &v.ColaboradorNome,
		&projetoID, &processoID, &tarefaID, &v.Nivel,
		&funcao, &descricao, &dataInicio, &dataFim, &v.Status,
		&v.CriadoEm, &v.AtualizadoEm,
		&v.ProjetoNome, &processoNome, &tarefaNome,
	)
	if err != nil {
		return nil, err
	}

	v.ProjetoID = projetoID.Int64
	v.ProcessoID = intPtr(processoID)
	v.TarefaID = intPtr(tarefaID)
	v.Funcao = textoPtr(funcao)
	v.Descricao = textoPtr(descricao)
	v.DataInicio = textoPtr(dataInicio)
	v.DataFim = textoPtr(dataFim)
	v.ProcessoNome = textoPtr(processoNome)
	v.TarefaNome = textoPtr(tarefaNome)
	return &v, nil
}

// DestinoExiste confere se projeto, processo ou tarefa existe.
func (r *Repository) DestinoExiste(ctx context.Context, tipo string, id int64) error {
	var tabela string
	var naoEncontrado *Erro

	switch tipo {
	case "projeto":
		tabela, naoEncontrado = "projetos", ErrProjetoNaoEncontrado
	case "processo":
		tabela, naoEncontrado = "processos", ErrProcessoNaoEncontrado
	case "tarefa":
		tabela, naoEncontrado = "tarefas", ErrTarefaNaoEncontrada
	default:
		return erroInvalido("alvo_tipo deve ser projeto, processo ou tarefa")
	}

	// "tabela" vem do switch acima (valores fixos), nunca do usuário.
	var existe bool

	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM `+tabela+` WHERE id = ?)`, id,
	).Scan(&existe)
	if err != nil {
		return err
	}

	if !existe {
		return naoEncontrado
	}

	return nil
}

func (r *Repository) CriarRelacao(
	ctx context.Context,
	colaboradorID int64,
	projetoID, processoID, tarefaID *int64,
	c RelacaoCampos,
	status string,
) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO colaboradores_relacoes (
			colaborador_id, projeto_id, processo_id, tarefa_id,
			funcao, descricao, data_inicio, data_fim, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		colaboradorID, projetoID, processoID, tarefaID,
		c.Funcao, c.Descricao, c.DataInicio, c.DataFim, status,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) BuscarRelacao(ctx context.Context, id int64) (*Relacao, error) {
	v, err := scanRelacao(r.db.QueryRowContext(ctx, selectRelacao+` WHERE r.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrRelacaoNaoEncontrada)
	}
	return v, nil
}

func (r *Repository) ListarRelacoes(ctx context.Context, f FiltrosRelacao) ([]Relacao, error) {
	query := selectRelacao + ` WHERE 1 = 1`
	args := []any{}

	if f.ColaboradorID > 0 {
		query += ` AND r.colaborador_id = ?`
		args = append(args, f.ColaboradorID)
	}
	if f.ProjetoID > 0 {
		query += ` AND ` + exprProjeto + ` = ?`
		args = append(args, f.ProjetoID)
	}
	if f.ProcessoID > 0 {
		query += ` AND ` + exprProcesso + ` = ?`
		args = append(args, f.ProcessoID)
	}
	if f.TarefaID > 0 {
		query += ` AND r.tarefa_id = ?`
		args = append(args, f.TarefaID)
	}
	if f.Nivel != "" {
		query += ` AND (` + exprNivel + `) = ?`
		args = append(args, f.Nivel)
	}
	if f.Status != "" {
		query += ` AND r.status = ?`
		args = append(args, f.Status)
	}

	query += ` ORDER BY r.id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Relacao, 0)

	for rows.Next() {
		v, err := scanRelacao(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *v)
	}

	return resultado, rows.Err()
}

func (r *Repository) AtualizarRelacao(ctx context.Context, id int64, c RelacaoCampos, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE colaboradores_relacoes
		SET funcao = ?, descricao = ?, data_inicio = ?, data_fim = ?, status = ?
		WHERE id = ?
	`, c.Funcao, c.Descricao, c.DataInicio, c.DataFim, status, id)
	return err
}

// AtualizarStatusRelacao: concluir/cancelar preenche data_fim com hoje (se vazia);
// reativar limpa a data_fim.
func (r *Repository) AtualizarStatusRelacao(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE colaboradores_relacoes
		SET
			status = ?,
			data_fim = CASE
				WHEN ? = 'ativo' THEN NULL
				ELSE COALESCE(data_fim, CURDATE())
			END
		WHERE id = ?
	`, status, status, id)
	return err
}

func (r *Repository) ExcluirRelacao(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM colaboradores_relacoes WHERE id = ?`, id)
	return err
}