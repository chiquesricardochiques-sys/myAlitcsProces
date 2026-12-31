package core

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"gestor-api/internal/httpx"
)

// *sql.DB e *sql.Tx atendem a esta interface.
type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// -------------------------------------------------
// Catálogo
// -------------------------------------------------

func (r *Repository) Etapas(ctx context.Context) ([]Etapa, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, slug, nome, COALESCE(descricao, ''), ordem
		FROM etapas
		ORDER BY ordem
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Etapa, 0, 8)

	for rows.Next() {
		var e Etapa
		if err := rows.Scan(&e.ID, &e.Slug, &e.Nome, &e.Descricao, &e.Ordem); err != nil {
			return nil, err
		}
		lista = append(lista, e)
	}

	return lista, rows.Err()
}

const colunasPlugin = `p.id, p.slug, p.nome, COALESCE(p.descricao, ''), p.icone, p.cor, p.grupo, p.ordem`

func scanPlugin(sc interface{ Scan(...any) error }, extra ...any) (Plugin, error) {
	var p Plugin

	dest := append([]any{&p.ID, &p.Slug, &p.Nome, &p.Descricao, &p.Icone, &p.Cor, &p.Grupo, &p.Ordem}, extra...)
	err := sc.Scan(dest...)
	p.Etapas = []string{}

	return p, err
}

func (r *Repository) Plugins(ctx context.Context) ([]Plugin, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT `+colunasPlugin+` FROM plugins p ORDER BY p.ordem`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Plugin, 0, 24)
	indice := make(map[uint64]int, 24)

	for rows.Next() {
		p, err := scanPlugin(rows)
		if err != nil {
			return nil, err
		}
		indice[p.ID] = len(lista)
		lista = append(lista, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pe, err := r.DB.QueryContext(ctx, `
		SELECT pe.plugin_id, e.slug
		FROM plugin_etapas pe
		JOIN etapas e ON e.id = pe.etapa_id
		ORDER BY e.ordem
	`)
	if err != nil {
		return nil, err
	}
	defer pe.Close()

	for pe.Next() {
		var pluginID uint64
		var slug string
		if err := pe.Scan(&pluginID, &slug); err != nil {
			return nil, err
		}
		if i, ok := indice[pluginID]; ok {
			lista[i].Etapas = append(lista[i].Etapas, slug)
		}
	}

	return lista, pe.Err()
}

func (r *Repository) Relacoes(ctx context.Context) ([]Relacao, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT po.slug, pd.slug, r.tipo, r.pct
		FROM plugin_relacoes r
		JOIN plugins po ON po.id = r.origem_id
		JOIN plugins pd ON pd.id = r.destino_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Relacao, 0, 128)

	for rows.Next() {
		var x Relacao
		if err := rows.Scan(&x.Origem, &x.Destino, &x.Tipo, &x.Pct); err != nil {
			return nil, err
		}
		lista = append(lista, x)
	}

	return lista, rows.Err()
}

// -------------------------------------------------
// Projetos
// -------------------------------------------------

const selectProjeto = `
	SELECT p.id, p.nome, COALESCE(p.descricao, ''), p.status, e.slug, e.nome,
	       (SELECT COUNT(*) FROM projeto_plugins pp WHERE pp.projeto_id = p.id AND pp.ativo = 1),
	       p.criado_em, p.atualizado_em
	FROM projetos p
	JOIN etapas e ON e.id = p.etapa_id
`

func scanProjeto(sc interface{ Scan(...any) error }) (Projeto, error) {
	var p Projeto
	err := sc.Scan(&p.ID, &p.Nome, &p.Descricao, &p.Status, &p.Etapa, &p.EtapaNome,
		&p.PluginsAtivos, &p.CriadoEm, &p.AtualizadoEm)
	return p, err
}

func (r *Repository) ListarProjetos(ctx context.Context) ([]Projeto, error) {
	rows, err := r.DB.QueryContext(ctx, selectProjeto+` ORDER BY p.atualizado_em DESC, p.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Projeto, 0, 16)

	for rows.Next() {
		p, err := scanProjeto(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}

	return lista, rows.Err()
}

func (r *Repository) BuscarProjeto(ctx context.Context, id uint64) (*Projeto, error) {
	p, err := scanProjeto(r.DB.QueryRowContext(ctx, selectProjeto+` WHERE p.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.NaoEncontrado("projeto")
	}
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *Repository) InserirProjeto(ctx context.Context, q dbtx, nome, descricao string) (uint64, error) {
	// Todo projeto nasce na primeira etapa da jornada.
	res, err := q.ExecContext(ctx, `
		INSERT INTO projetos (nome, descricao, etapa_id)
		SELECT ?, NULLIF(?, ''), id FROM etapas ORDER BY ordem LIMIT 1
	`, nome, descricao)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil || id == 0 {
		return 0, errors.New("não foi possível criar o projeto (as etapas foram carregadas? rode o 03_seed.sql)")
	}

	return uint64(id), nil
}

func (r *Repository) AtualizarProjeto(ctx context.Context, id uint64, nome, descricao, status string) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE projetos SET nome = ?, descricao = NULLIF(?, ''), status = ? WHERE id = ?
	`, nome, descricao, status, id)
	return err
}

func (r *Repository) ExcluirProjeto(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM projetos WHERE id = ?`, id)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) ProjetoExiste(ctx context.Context, id uint64) (bool, error) {
	var existe bool
	err := r.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM projetos WHERE id = ?)`, id).Scan(&existe)
	return existe, err
}

func (r *Repository) MudarEtapa(ctx context.Context, projetoID, etapaID uint64) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE projetos SET etapa_id = ? WHERE id = ?`, etapaID, projetoID)
	return err
}

// -------------------------------------------------
// Plugins do projeto
// -------------------------------------------------

func (r *Repository) LigarPlugin(ctx context.Context, q dbtx, projetoID, pluginID uint64) error {
	_, err := q.ExecContext(ctx, `
		INSERT INTO projeto_plugins (projeto_id, plugin_id, ativo) VALUES (?, ?, 1)
		ON DUPLICATE KEY UPDATE ativo = 1
	`, projetoID, pluginID)
	return err
}

func (r *Repository) DesligarPlugin(ctx context.Context, projetoID, pluginID uint64) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE projeto_plugins SET ativo = 0 WHERE projeto_id = ? AND plugin_id = ?
	`, projetoID, pluginID)
	return err
}

// Plugins ligados, com contagem de itens numa única consulta.
func (r *Repository) PluginsDoProjeto(ctx context.Context, projetoID uint64) ([]PluginDoProjeto, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT `+colunasPlugin+`,
		       COUNT(i.id),
		       CAST(COALESCE(SUM(i.status IN ('sugerido', 'previsto')), 0) AS SIGNED),
		       pp.ligado_em
		FROM projeto_plugins pp
		JOIN plugins p ON p.id = pp.plugin_id
		LEFT JOIN registros i ON i.projeto_id = pp.projeto_id AND i.plugin_id = pp.plugin_id
		WHERE pp.projeto_id = ? AND pp.ativo = 1
		GROUP BY p.id, pp.ligado_em
		ORDER BY p.ordem
	`, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]PluginDoProjeto, 0, 24)

	for rows.Next() {
		var x PluginDoProjeto
		p, err := scanPlugin(rows, &x.Registros, &x.Sugeridos, &x.LigadoEm)
		if err != nil {
			return nil, err
		}
		x.Plugin = p
		x.Registros -= x.Sugeridos
		lista = append(lista, x)
	}

	return lista, rows.Err()
}

// -------------------------------------------------
// Eventos
// -------------------------------------------------

func (r *Repository) InserirEvento(ctx context.Context, projetoID uint64, tipo, origem string, registroID uint64, dados []byte) error {
	var d any
	if len(dados) > 0 && string(dados) != "null" {
		d = string(dados) // string, não []byte: coluna JSON não aceita binário
	}

	var reg any
	if registroID > 0 {
		reg = registroID
	}

	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO eventos (projeto_id, tipo, origem, registro_id, dados) VALUES (?, ?, ?, ?, ?)
	`, projetoID, tipo, origem, reg, d)
	return err
}

func (r *Repository) Eventos(ctx context.Context, projetoID uint64, limite int) ([]Evento, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, projeto_id, tipo, origem, dados, criado_em
		FROM eventos
		WHERE projeto_id = ?
		ORDER BY id DESC
		LIMIT ?
	`, projetoID, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Evento, 0, limite)

	for rows.Next() {
		var e Evento
		var dados sql.NullString
		if err := rows.Scan(&e.ID, &e.ProjetoID, &e.Tipo, &e.Origem, &dados, &e.CriadoEm); err != nil {
			return nil, err
		}
		if dados.Valid && strings.TrimSpace(dados.String) != "" {
			e.Dados = []byte(dados.String)
		}
		lista = append(lista, e)
	}

	return lista, rows.Err()
}
