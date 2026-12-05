package recursos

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

// =====================================================
// CATEGORIAS
// =====================================================

const selectCategoria = `
	SELECT
		id, nome, descricao, status,
		DATE_FORMAT(criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(atualizado_em, '%Y-%m-%d %H:%i:%s')
	FROM recursos_categorias
`

func scanCategoria(row scanner) (*Categoria, error) {
	var c Categoria
	var descricao sql.NullString

	err := row.Scan(&c.ID, &c.Nome, &descricao, &c.Status, &c.CriadoEm, &c.AtualizadoEm)
	if err != nil {
		return nil, err
	}

	c.Descricao = textoPtr(descricao)
	return &c, nil
}

func (r *Repository) ListarCategorias(ctx context.Context, status string) ([]Categoria, error) {
	query := selectCategoria
	args := []any{}

	if status != "" {
		query += ` WHERE status = ?`
		args = append(args, status)
	}

	query += ` ORDER BY nome ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Categoria, 0)

	for rows.Next() {
		c, err := scanCategoria(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *c)
	}

	return resultado, rows.Err()
}

func (r *Repository) BuscarCategoria(ctx context.Context, id int64) (*Categoria, error) {
	c, err := scanCategoria(r.db.QueryRowContext(ctx, selectCategoria+` WHERE id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrCategoriaNaoEncontrada)
	}
	return c, nil
}

func (r *Repository) CriarCategoria(ctx context.Context, nome string, descricao *string, status string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO recursos_categorias (nome, descricao, status)
		VALUES (?, ?, ?)
	`, nome, descricao, status)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) AtualizarCategoria(ctx context.Context, id int64, nome string, descricao *string, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE recursos_categorias
		SET nome = ?, descricao = ?, status = ?
		WHERE id = ?
	`, nome, descricao, status, id)
	return err
}

func (r *Repository) CategoriaAtiva(ctx context.Context, id int64) (bool, error) {
	var existe bool

	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM recursos_categorias
			WHERE id = ? AND status = 'ativo'
		)
	`, id).Scan(&existe)

	return existe, err
}

// =====================================================
// RECURSOS
// =====================================================

const selectRecurso = `
	SELECT
		r.id, r.categoria_id, r.nome, r.descricao, r.link, r.observacao,
		r.ordem, r.status,
		c.nome,
		(SELECT COUNT(*) FROM recursos_itens i WHERE i.recurso_id = r.id),
		DATE_FORMAT(r.criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(r.atualizado_em, '%Y-%m-%d %H:%i:%s')
	FROM recursos r
	INNER JOIN recursos_categorias c ON c.id = r.categoria_id
`

func scanRecurso(row scanner) (*Recurso, error) {
	var rec Recurso
	var descricao, link, observacao sql.NullString

	err := row.Scan(
		&rec.ID, &rec.CategoriaID, &rec.Nome, &descricao, &link, &observacao,
		&rec.Ordem, &rec.Status, &rec.NomeCategoria, &rec.TotalItens,
		&rec.CriadoEm, &rec.AtualizadoEm,
	)
	if err != nil {
		return nil, err
	}

	rec.Descricao = textoPtr(descricao)
	rec.Link = textoPtr(link)
	rec.Observacao = textoPtr(observacao)
	return &rec, nil
}

func (r *Repository) ListarRecursos(ctx context.Context, f FiltrosRecurso) ([]Recurso, error) {
	query := selectRecurso + ` WHERE 1 = 1`
	args := []any{}

	if f.CategoriaID > 0 {
		query += ` AND r.categoria_id = ?`
		args = append(args, f.CategoriaID)
	}

	if f.Status != "" {
		query += ` AND r.status = ?`
		args = append(args, f.Status)
	}

	if f.Busca != "" {
		query += ` AND (r.nome LIKE ? OR r.descricao LIKE ? OR c.nome LIKE ?)`
		busca := "%" + f.Busca + "%"
		args = append(args, busca, busca, busca)
	}

	query += ` ORDER BY r.ordem ASC, r.nome ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Recurso, 0)

	for rows.Next() {
		rec, err := scanRecurso(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *rec)
	}

	return resultado, rows.Err()
}

func (r *Repository) BuscarRecurso(ctx context.Context, id int64) (*Recurso, error) {
	rec, err := scanRecurso(r.db.QueryRowContext(ctx, selectRecurso+` WHERE r.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrRecursoNaoEncontrado)
	}
	return rec, nil
}

func (r *Repository) BuscarRecursoDetalhe(ctx context.Context, id int64) (*RecursoDetalhe, error) {
	rec, err := r.BuscarRecurso(ctx, id)
	if err != nil {
		return nil, err
	}

	itens, err := r.ListarItens(ctx, FiltrosItem{RecursoID: id})
	if err != nil {
		return nil, err
	}

	// Total investido = tudo que saiu menos o que entrou com vendas.
	var total float64

	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CASE WHEN tipo = 'venda' THEN -valor ELSE valor END), 0)
		FROM recursos_gastos
		WHERE recurso_id = ?
	`, id).Scan(&total)
	if err != nil {
		return nil, err
	}

	return &RecursoDetalhe{Recurso: *rec, Itens: itens, TotalInvestido: total}, nil
}

func (r *Repository) CriarRecurso(ctx context.Context, in RecursoInput, status string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO recursos (categoria_id, nome, descricao, link, observacao, ordem, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, in.CategoriaID, in.Nome, in.Descricao, in.Link, in.Observacao, in.Ordem, status)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) AtualizarRecurso(ctx context.Context, id int64, in RecursoInput, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE recursos
		SET categoria_id = ?, nome = ?, descricao = ?, link = ?,
		    observacao = ?, ordem = ?, status = ?
		WHERE id = ?
	`, in.CategoriaID, in.Nome, in.Descricao, in.Link, in.Observacao, in.Ordem, status, id)
	return err
}

func (r *Repository) ExcluirRecurso(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM recursos WHERE id = ?`, id)
	if err != nil {
		return err
	}

	linhas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if linhas == 0 {
		return ErrRecursoNaoEncontrado
	}

	return nil
}

// ContarDependenciasRecurso soma itens, vínculos, gastos e necessidades.
func (r *Repository) ContarDependenciasRecurso(ctx context.Context, id int64) (int64, error) {
	var total int64

	err := r.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM recursos_itens        WHERE recurso_id = ?) +
			(SELECT COUNT(*) FROM recursos_vinculos     WHERE recurso_id = ?) +
			(SELECT COUNT(*) FROM recursos_gastos       WHERE recurso_id = ?) +
			(SELECT COUNT(*) FROM recursos_necessidades WHERE recurso_id = ?)
	`, id, id, id, id).Scan(&total)

	return total, err
}

func (r *Repository) StatusRecurso(ctx context.Context, id int64) (string, error) {
	var status string

	err := r.db.QueryRowContext(ctx,
		`SELECT status FROM recursos WHERE id = ?`, id,
	).Scan(&status)

	return status, semLinhas(err, ErrRecursoNaoEncontrado)
}

// =====================================================
// ITENS
// =====================================================

const selectItem = `
	SELECT
		id, recurso_id, modelo, fabricante, versao, especificacoes,
		codigo, numero_serie,
		DATE_FORMAT(data_compra, '%Y-%m-%d'),
		valor_compra, estado, observacao,
		DATE_FORMAT(criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(atualizado_em, '%Y-%m-%d %H:%i:%s')
	FROM recursos_itens
`

func scanItem(row scanner) (*Item, error) {
	var it Item
	var fabricante, especificacoes, codigo, serie, dataCompra, observacao sql.NullString
	var valor sql.NullFloat64

	err := row.Scan(
		&it.ID, &it.RecursoID, &it.Modelo, &fabricante, &it.Versao,
		&especificacoes, &codigo, &serie, &dataCompra, &valor,
		&it.Estado, &observacao, &it.CriadoEm, &it.AtualizadoEm,
	)
	if err != nil {
		return nil, err
	}

	it.Fabricante = textoPtr(fabricante)
	it.Especificacoes = textoPtr(especificacoes)
	it.Codigo = textoPtr(codigo)
	it.NumeroSerie = textoPtr(serie)
	it.DataCompra = textoPtr(dataCompra)
	it.ValorCompra = floatPtr(valor)
	it.Observacao = textoPtr(observacao)
	return &it, nil
}

func (r *Repository) ListarItens(ctx context.Context, f FiltrosItem) ([]Item, error) {
	query := selectItem + ` WHERE 1 = 1`
	args := []any{}

	if f.RecursoID > 0 {
		query += ` AND recurso_id = ?`
		args = append(args, f.RecursoID)
	}

	if f.Estado != "" {
		query += ` AND estado = ?`
		args = append(args, f.Estado)
	}

	if f.Versao > 0 {
		query += ` AND versao = ?`
		args = append(args, f.Versao)
	}

	query += ` ORDER BY recurso_id ASC, versao DESC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Item, 0)

	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *it)
	}

	return resultado, rows.Err()
}

func (r *Repository) BuscarItem(ctx context.Context, id int64) (*Item, error) {
	it, err := scanItem(r.db.QueryRowContext(ctx, selectItem+` WHERE id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrItemNaoEncontrado)
	}
	return it, nil
}

func (r *Repository) BuscarItensPorIDs(ctx context.Context, ids []int64) ([]Item, error) {
	if len(ids) == 0 {
		return []Item{}, nil
	}

	marcas := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	rows, err := r.db.QueryContext(ctx,
		selectItem+` WHERE id IN (`+marcas+`) ORDER BY id ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Item, 0, len(ids))

	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *it)
	}

	return resultado, rows.Err()
}

// CriarItens cria N unidades iguais em uma única transação.
func (r *Repository) CriarItens(ctx context.Context, in ItemInput, quantidade int) ([]int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	versao := in.Versao

	if versao == 0 {
		var maior sql.NullInt64

		err := tx.QueryRowContext(ctx,
			`SELECT MAX(versao) FROM recursos_itens WHERE recurso_id = ?`,
			in.RecursoID,
		).Scan(&maior)
		if err != nil {
			return nil, err
		}

		switch {
		case !maior.Valid || maior.Int64 < 1:
			versao = 1
		case in.NovaVersao:
			versao = int(maior.Int64) + 1
		default:
			versao = int(maior.Int64)
		}
	}

	ids := make([]int64, 0, quantidade)

	for i := 0; i < quantidade; i++ {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO recursos_itens (
				recurso_id, modelo, fabricante, versao, especificacoes,
				codigo, numero_serie, data_compra, valor_compra, estado, observacao
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`,
			in.RecursoID, in.Modelo, in.Fabricante, versao, in.Especificacoes,
			in.Codigo, in.NumeroSerie, in.DataCompra, in.ValorCompra,
			in.Estado, in.Observacao,
		)
		if err != nil {
			return nil, err
		}

		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return ids, nil
}

func (r *Repository) AtualizarItem(ctx context.Context, id int64, in ItemInput) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE recursos_itens
		SET
			modelo = ?,
			fabricante = ?,
			versao = COALESCE(NULLIF(?, 0), versao),
			especificacoes = ?,
			codigo = ?,
			numero_serie = ?,
			data_compra = ?,
			valor_compra = ?,
			observacao = ?
		WHERE id = ?
	`,
		in.Modelo, in.Fabricante, in.Versao, in.Especificacoes,
		in.Codigo, in.NumeroSerie, in.DataCompra, in.ValorCompra,
		in.Observacao, id,
	)
	return err
}

// AtualizarEstadoItem muda o estado. Descartado/vendido encerra os vínculos ativos.
func (r *Repository) AtualizarEstadoItem(ctx context.Context, id int64, estado string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existe int64

	err = tx.QueryRowContext(ctx,
		`SELECT id FROM recursos_itens WHERE id = ? FOR UPDATE`, id,
	).Scan(&existe)
	if err != nil {
		return semLinhas(err, ErrItemNaoEncontrado)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE recursos_itens SET estado = ? WHERE id = ?`, estado, id); err != nil {
		return err
	}

	if estado == "descartado" || estado == "vendido" {
		if err := encerrarVinculosDoItem(ctx, tx, id); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func encerrarVinculosDoItem(ctx context.Context, tx *sql.Tx, itemID int64) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE recursos_vinculos
		SET status = 'encerrado', data_fim = COALESCE(data_fim, CURDATE())
		WHERE item_id = ? AND status = 'ativo'
	`, itemID)
	return err
}

// EstadoDoItem confirma que o item pertence ao recurso e devolve o estado.
func (r *Repository) EstadoDoItem(ctx context.Context, itemID, recursoID int64) (string, error) {
	var estado string

	err := r.db.QueryRowContext(ctx,
		`SELECT estado FROM recursos_itens WHERE id = ? AND recurso_id = ?`,
		itemID, recursoID,
	).Scan(&estado)

	return estado, semLinhas(err, ErrItemInvalido)
}

// =====================================================
// VÍNCULOS
// =====================================================

const selectVinculo = `
	SELECT
		v.id, v.recurso_id, v.item_id, v.projeto_id, v.processo_id, v.tarefa_id,
		v.nivel, v.status,
		DATE_FORMAT(v.data_inicio, '%Y-%m-%d'),
		DATE_FORMAT(v.data_fim, '%Y-%m-%d'),
		v.observacao,
		DATE_FORMAT(v.criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(v.atualizado_em, '%Y-%m-%d %H:%i:%s'),
		r.nome, i.modelo, p.nome, pr.nome, t.nome
	FROM recursos_vinculos v
	INNER JOIN recursos r  ON r.id  = v.recurso_id
	INNER JOIN projetos p  ON p.id  = v.projeto_id
	LEFT  JOIN recursos_itens i ON i.id  = v.item_id
	LEFT  JOIN processos pr     ON pr.id = v.processo_id
	LEFT  JOIN tarefas t        ON t.id  = v.tarefa_id
`

func scanVinculo(row scanner) (*Vinculo, error) {
	var v Vinculo
	var itemID, processoID, tarefaID sql.NullInt64
	var dataInicio, dataFim, observacao, itemModelo, processoNome, tarefaNome sql.NullString

	err := row.Scan(
		&v.ID, &v.RecursoID, &itemID, &v.ProjetoID, &processoID, &tarefaID,
		&v.Nivel, &v.Status, &dataInicio, &dataFim, &observacao,
		&v.CriadoEm, &v.AtualizadoEm,
		&v.RecursoNome, &itemModelo, &v.ProjetoNome, &processoNome, &tarefaNome,
	)
	if err != nil {
		return nil, err
	}

	v.ItemID = intPtr(itemID)
	v.ProcessoID = intPtr(processoID)
	v.TarefaID = intPtr(tarefaID)
	v.DataInicio = textoPtr(dataInicio)
	v.DataFim = textoPtr(dataFim)
	v.Observacao = textoPtr(observacao)
	v.ItemModelo = textoPtr(itemModelo)
	v.ProcessoNome = textoPtr(processoNome)
	v.TarefaNome = textoPtr(tarefaNome)
	return &v, nil
}

// ResolverDestino descobre projeto/processo/tarefa a partir do alvo escolhido.
func (r *Repository) ResolverDestino(ctx context.Context, tipo string, alvoID int64) (*Destino, error) {
	d := &Destino{}

	switch tipo {
	case "projeto":
		err := r.db.QueryRowContext(ctx,
			`SELECT id FROM projetos WHERE id = ?`, alvoID,
		).Scan(&d.ProjetoID)
		if err != nil {
			return nil, semLinhas(err, ErrProjetoNaoEncontrado)
		}

	case "processo":
		var processoID int64

		err := r.db.QueryRowContext(ctx,
			`SELECT id, projeto_id FROM processos WHERE id = ?`, alvoID,
		).Scan(&processoID, &d.ProjetoID)
		if err != nil {
			return nil, semLinhas(err, ErrProcessoNaoEncontrado)
		}

		d.ProcessoID = &processoID

	case "tarefa":
		var tarefaID, processoID int64

		err := r.db.QueryRowContext(ctx, `
			SELECT t.id, t.processo_id, p.projeto_id
			FROM tarefas t
			INNER JOIN processos p ON p.id = t.processo_id
			WHERE t.id = ?
		`, alvoID).Scan(&tarefaID, &processoID, &d.ProjetoID)
		if err != nil {
			return nil, semLinhas(err, ErrTarefaNaoEncontrada)
		}

		d.ProcessoID = &processoID
		d.TarefaID = &tarefaID
	}

	return d, nil
}

// CriarVinculo não grava "nivel" nem "destino_chave": são colunas geradas pelo banco.
func (r *Repository) CriarVinculo(ctx context.Context, in VinculoInput, d Destino) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO recursos_vinculos (
			recurso_id, item_id, projeto_id, processo_id, tarefa_id,
			data_inicio, data_fim, observacao
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		in.RecursoID, in.ItemID, d.ProjetoID, d.ProcessoID, d.TarefaID,
		in.DataInicio, in.DataFim, in.Observacao,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) BuscarVinculo(ctx context.Context, id int64) (*Vinculo, error) {
	v, err := scanVinculo(r.db.QueryRowContext(ctx, selectVinculo+` WHERE v.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrVinculoNaoEncontrado)
	}
	return v, nil
}

func (r *Repository) ListarVinculos(ctx context.Context, f FiltrosVinculos) ([]Vinculo, error) {
	query := selectVinculo + ` WHERE 1 = 1`
	args := []any{}

	if f.ProjetoID > 0 {
		query += ` AND v.projeto_id = ?`
		args = append(args, f.ProjetoID)
	}
	if f.ProcessoID > 0 {
		query += ` AND v.processo_id = ?`
		args = append(args, f.ProcessoID)
	}
	if f.TarefaID > 0 {
		query += ` AND v.tarefa_id = ?`
		args = append(args, f.TarefaID)
	}
	if f.RecursoID > 0 {
		query += ` AND v.recurso_id = ?`
		args = append(args, f.RecursoID)
	}
	if f.ItemID > 0 {
		query += ` AND v.item_id = ?`
		args = append(args, f.ItemID)
	}
	if f.Nivel != "" {
		query += ` AND v.nivel = ?`
		args = append(args, f.Nivel)
	}
	if f.Status != "" {
		query += ` AND v.status = ?`
		args = append(args, f.Status)
	}

	query += ` ORDER BY v.id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Vinculo, 0)

	for rows.Next() {
		v, err := scanVinculo(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *v)
	}

	return resultado, rows.Err()
}

func (r *Repository) AtualizarVinculo(ctx context.Context, id int64, in VinculoAtualizarInput) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE recursos_vinculos
		SET data_inicio = ?, data_fim = ?, observacao = ?
		WHERE id = ?
	`, in.DataInicio, in.DataFim, in.Observacao, id)
	return err
}

func (r *Repository) EncerrarVinculo(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE recursos_vinculos
		SET status = 'encerrado', data_fim = COALESCE(data_fim, CURDATE())
		WHERE id = ?
	`, id)
	return err
}

func (r *Repository) ExcluirVinculo(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM recursos_vinculos WHERE id = ?`, id)
	return err
}

// =====================================================
// OCORRÊNCIAS
// =====================================================

const selectOcorrencia = `
	SELECT
		o.id, o.item_id, i.recurso_id, o.tipo, o.titulo, o.descricao,
		DATE_FORMAT(o.data_ocorrencia, '%Y-%m-%d'),
		o.prioridade, o.status, o.responsavel, o.servico_realizado,
		o.valor_estimado, o.valor_final,
		DATE_FORMAT(o.data_inicio_reparo, '%Y-%m-%d'),
		DATE_FORMAT(o.data_conclusao, '%Y-%m-%d'),
		o.observacao,
		DATE_FORMAT(o.criado_em, '%Y-%m-%d %H:%i:%s'),
		DATE_FORMAT(o.atualizado_em, '%Y-%m-%d %H:%i:%s'),
		i.modelo, r.nome
	FROM recursos_ocorrencias o
	INNER JOIN recursos_itens i ON i.id = o.item_id
	INNER JOIN recursos r       ON r.id = i.recurso_id
`

func scanOcorrencia(row scanner) (*Ocorrencia, error) {
	var o Ocorrencia
	var descricao, responsavel, servico, dataInicio, dataConclusao, observacao sql.NullString
	var valorEstimado, valorFinal sql.NullFloat64

	err := row.Scan(
		&o.ID, &o.ItemID, &o.RecursoID, &o.Tipo, &o.Titulo, &descricao,
		&o.DataOcorrencia, &o.Prioridade, &o.Status, &responsavel, &servico,
		&valorEstimado, &valorFinal, &dataInicio, &dataConclusao, &observacao,
		&o.CriadoEm, &o.AtualizadoEm, &o.ItemModelo, &o.RecursoNome,
	)
	if err != nil {
		return nil, err
	}

	o.Descricao = textoPtr(descricao)
	o.Responsavel = textoPtr(responsavel)
	o.ServicoRealizado = textoPtr(servico)
	o.ValorEstimado = floatPtr(valorEstimado)
	o.ValorFinal = floatPtr(valorFinal)
	o.DataInicioReparo = textoPtr(dataInicio)
	o.DataConclusao = textoPtr(dataConclusao)
	o.Observacao = textoPtr(observacao)
	return &o, nil
}

// CriarOcorrencia abre a ocorrência e marca o item como quebrado (mesma transação).
func (r *Repository) CriarOcorrencia(ctx context.Context, in OcorrenciaInput) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var estado string

	err = tx.QueryRowContext(ctx,
		`SELECT estado FROM recursos_itens WHERE id = ? FOR UPDATE`, in.ItemID,
	).Scan(&estado)
	if err != nil {
		return 0, semLinhas(err, ErrItemNaoEncontrado)
	}

	if estado == "descartado" || estado == "vendido" {
		return 0, erroInvalido("não é possível abrir ocorrência para item descartado ou vendido")
	}

	res, err := tx.ExecContext(ctx, `
		INSERT INTO recursos_ocorrencias (
			item_id, tipo, titulo, descricao, data_ocorrencia,
			prioridade, status, responsavel, valor_estimado, observacao
		) VALUES (?, ?, ?, ?, ?, ?, 'aberta', ?, ?, ?)
	`,
		in.ItemID, in.Tipo, in.Titulo, in.Descricao, in.DataOcorrencia,
		in.Prioridade, in.Responsavel, in.ValorEstimado, in.Observacao,
	)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE recursos_itens SET estado = 'quebrado' WHERE id = ?`, in.ItemID); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return id, nil
}

func (r *Repository) BuscarOcorrencia(ctx context.Context, id int64) (*Ocorrencia, error) {
	o, err := scanOcorrencia(r.db.QueryRowContext(ctx, selectOcorrencia+` WHERE o.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrOcorrenciaNaoEncontrada)
	}
	return o, nil
}

func (r *Repository) ListarOcorrencias(ctx context.Context, f FiltrosOcorrencias) ([]Ocorrencia, error) {
	query := selectOcorrencia + ` WHERE 1 = 1`
	args := []any{}

	if f.RecursoID > 0 {
		query += ` AND i.recurso_id = ?`
		args = append(args, f.RecursoID)
	}
	if f.ItemID > 0 {
		query += ` AND o.item_id = ?`
		args = append(args, f.ItemID)
	}
	if f.Status != "" {
		query += ` AND o.status = ?`
		args = append(args, f.Status)
	}
	if f.Tipo != "" {
		query += ` AND o.tipo = ?`
		args = append(args, f.Tipo)
	}
	if f.Prioridade != "" {
		query += ` AND o.prioridade = ?`
		args = append(args, f.Prioridade)
	}

	query += ` ORDER BY o.id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Ocorrencia, 0)

	for rows.Next() {
		o, err := scanOcorrencia(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *o)
	}

	return resultado, rows.Err()
}

func (r *Repository) AtualizarOcorrencia(ctx context.Context, id int64, in OcorrenciaAtualizarInput) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE recursos_ocorrencias
		SET
			tipo = ?, titulo = ?, descricao = ?, data_ocorrencia = ?,
			prioridade = ?, responsavel = ?, servico_realizado = ?,
			valor_estimado = ?, valor_final = ?,
			data_inicio_reparo = ?, data_conclusao = ?, observacao = ?
		WHERE id = ?
	`,
		in.Tipo, in.Titulo, in.Descricao, in.DataOcorrencia,
		in.Prioridade, in.Responsavel, in.ServicoRealizado,
		in.ValorEstimado, in.ValorFinal,
		in.DataInicioReparo, in.DataConclusao, in.Observacao, id,
	)
	return err
}

// AtualizarStatusOcorrencia muda o status e sincroniza o estado do item.
func (r *Repository) AtualizarStatusOcorrencia(ctx context.Context, id int64, in StatusOcorrenciaInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var itemID int64
	var atual string

	err = tx.QueryRowContext(ctx,
		`SELECT item_id, status FROM recursos_ocorrencias WHERE id = ? FOR UPDATE`, id,
	).Scan(&itemID, &atual)
	if err != nil {
		return semLinhas(err, ErrOcorrenciaNaoEncontrada)
	}

	if atual == "descartada" && in.Status != "descartada" {
		return erroInvalido("ocorrência descartada não pode ser reaberta")
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE recursos_ocorrencias
		SET
			status = ?,
			servico_realizado = COALESCE(?, servico_realizado),
			valor_final = COALESCE(?, valor_final),
			data_inicio_reparo = COALESCE(?, data_inicio_reparo, IF(? = 'em_reparo', CURDATE(), NULL)),
			data_conclusao = COALESCE(?, data_conclusao, IF(? IN ('resolvida', 'descartada'), CURDATE(), NULL))
		WHERE id = ?
	`,
		in.Status, in.ServicoRealizado, in.ValorFinal,
		in.DataInicioReparo, in.Status,
		in.DataConclusao, in.Status,
		id,
	)
	if err != nil {
		return err
	}

	const protegido = `AND estado NOT IN ('descartado', 'vendido')`

	switch in.Status {
	case "aberta", "em_avaliacao":
		_, err = tx.ExecContext(ctx,
			`UPDATE recursos_itens SET estado = 'quebrado' WHERE id = ? `+protegido, itemID)

	case "em_reparo":
		_, err = tx.ExecContext(ctx,
			`UPDATE recursos_itens SET estado = 'em_manutencao' WHERE id = ? `+protegido, itemID)

	case "resolvida":
		// Só volta a ficar disponível se não houver outra ocorrência em aberto.
		var abertas int

		err = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM recursos_ocorrencias
			WHERE item_id = ? AND id <> ?
			  AND status IN ('aberta', 'em_avaliacao', 'em_reparo')
		`, itemID, id).Scan(&abertas)

		if err == nil && abertas == 0 {
			_, err = tx.ExecContext(ctx,
				`UPDATE recursos_itens SET estado = 'disponivel' WHERE id = ? `+protegido, itemID)
		}

	case "descartada":
		_, err = tx.ExecContext(ctx,
			`UPDATE recursos_itens SET estado = 'descartado' WHERE id = ?`, itemID)

		if err == nil {
			err = encerrarVinculosDoItem(ctx, tx, itemID)
		}
	}

	if err != nil {
		return err
	}

	return tx.Commit()
}

// =====================================================
// GASTOS
// =====================================================

const selectGasto = `
	SELECT
		g.id, g.recurso_id, g.item_id, g.ocorrencia_id, g.conta_id,
		g.tipo, g.descricao, g.valor,
		DATE_FORMAT(g.data_gasto, '%Y-%m-%d'),
		g.observacao,
		DATE_FORMAT(g.criado_em, '%Y-%m-%d %H:%i:%s'),
		r.nome, i.modelo
	FROM recursos_gastos g
	INNER JOIN recursos r ON r.id = g.recurso_id
	LEFT  JOIN recursos_itens i ON i.id = g.item_id
`

func scanGasto(row scanner) (*Gasto, error) {
	var g Gasto
	var itemID, ocorrenciaID, contaID sql.NullInt64
	var observacao, modelo sql.NullString

	err := row.Scan(
		&g.ID, &g.RecursoID, &itemID, &ocorrenciaID, &contaID,
		&g.Tipo, &g.Descricao, &g.Valor, &g.DataGasto, &observacao,
		&g.CriadoEm, &g.RecursoNome, &modelo,
	)
	if err != nil {
		return nil, err
	}

	g.ItemID = intPtr(itemID)
	g.OcorrenciaID = intPtr(ocorrenciaID)
	g.ContaID = intPtr(contaID)
	g.Observacao = textoPtr(observacao)
	g.ItemModelo = textoPtr(modelo)
	return &g, nil
}

func (r *Repository) CriarGasto(ctx context.Context, in GastoInput) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO recursos_gastos (
			recurso_id, item_id, ocorrencia_id, conta_id,
			tipo, descricao, valor, data_gasto, observacao
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		in.RecursoID, in.ItemID, in.OcorrenciaID, in.ContaID,
		in.Tipo, in.Descricao, in.Valor, in.DataGasto, in.Observacao,
	)
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *Repository) BuscarGasto(ctx context.Context, id int64) (*Gasto, error) {
	g, err := scanGasto(r.db.QueryRowContext(ctx, selectGasto+` WHERE g.id = ?`, id))
	if err != nil {
		return nil, semLinhas(err, ErrGastoNaoEncontrado)
	}
	return g, nil
}

func (r *Repository) ListarGastos(ctx context.Context, f FiltrosGastos) ([]Gasto, error) {
	query := selectGasto + ` WHERE 1 = 1`
	args := []any{}

	if f.RecursoID > 0 {
		query += ` AND g.recurso_id = ?`
		args = append(args, f.RecursoID)
	}
	if f.ItemID > 0 {
		query += ` AND g.item_id = ?`
		args = append(args, f.ItemID)
	}
	if f.OcorrenciaID > 0 {
		query += ` AND g.ocorrencia_id = ?`
		args = append(args, f.OcorrenciaID)
	}
	if f.ContaID > 0 {
		query += ` AND g.conta_id = ?`
		args = append(args, f.ContaID)
	}
	if f.Tipo != "" {
		query += ` AND g.tipo = ?`
		args = append(args, f.Tipo)
	}

	query += ` ORDER BY g.data_gasto DESC, g.id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]Gasto, 0)

	for rows.Next() {
		g, err := scanGasto(rows)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, *g)
	}

	return resultado, rows.Err()
}

func (r *Repository) ExcluirGasto(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM recursos_gastos WHERE id = ?`, id)
	return err
}

func (r *Repository) ResumoGastos(ctx context.Context, recursoID int64) ([]GastoResumo, error) {
	query := `
		SELECT
			g.recurso_id, r.nome, g.tipo,
			COUNT(*), COALESCE(SUM(g.valor), 0)
		FROM recursos_gastos g
		INNER JOIN recursos r ON r.id = g.recurso_id
	`
	args := []any{}

	if recursoID > 0 {
		query += ` WHERE g.recurso_id = ?`
		args = append(args, recursoID)
	}

	query += ` GROUP BY g.recurso_id, r.nome, g.tipo ORDER BY r.nome, g.tipo`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resultado := make([]GastoResumo, 0)

	for rows.Next() {
		var item GastoResumo

		if err := rows.Scan(
			&item.RecursoID, &item.RecursoNome, &item.Tipo,
			&item.Quantidade, &item.Total,
		); err != nil {
			return nil, err
		}

		resultado = append(resultado, item)
	}

	return resultado, rows.Err()
}