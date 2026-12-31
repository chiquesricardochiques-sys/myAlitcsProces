package itens

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"gestor-api/internal/httpx"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// Confere, numa consulta só, que o plugin existe, que o projeto existe
// e que o plugin está ligado neste projeto.
func (r *Repository) PluginLigado(ctx context.Context, projetoID uint64, slug string) (*PluginInfo, error) {
	var (
		p       PluginInfo
		ativo   bool
		projeto bool
	)

	err := r.DB.QueryRowContext(ctx, `
		SELECT p.id, p.slug, p.nome, p.icone, p.cor,
		       COALESCE(pp.ativo, 0),
		       EXISTS(SELECT 1 FROM projetos WHERE id = ?)
		FROM plugins p
		LEFT JOIN projeto_plugins pp ON pp.plugin_id = p.id AND pp.projeto_id = ?
		WHERE p.slug = ?
	`, projetoID, projetoID, slug).Scan(&p.ID, &p.Slug, &p.Nome, &p.Icone, &p.Cor, &ativo, &projeto)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.NaoEncontrado("plugin")
	}
	if err != nil {
		return nil, err
	}
	if !projeto {
		return nil, httpx.NaoEncontrado("projeto")
	}
	if !ativo {
		return nil, httpx.Conflito("este plugin não está ligado ao projeto")
	}

	return &p, nil
}

const selectItem = `
	SELECT i.id, i.projeto_id, i.plugin_id, p.slug, i.titulo, COALESCE(i.descricao, ''),
	       i.status, i.prioridade, DATE_FORMAT(i.prazo, '%Y-%m-%d'), i.dados,
	       i.criado_em, i.atualizado_em
	FROM plugin_itens i
	JOIN plugins p ON p.id = i.plugin_id
`

func scanItem(sc interface{ Scan(...any) error }) (Item, error) {
	var (
		it    Item
		prazo sql.NullString
		dados sql.NullString
	)

	err := sc.Scan(&it.ID, &it.ProjetoID, &it.pluginID, &it.PluginSlug, &it.Titulo, &it.Descricao,
		&it.Status, &it.Prioridade, &prazo, &dados, &it.CriadoEm, &it.AtualizadoEm)
	if err != nil {
		return it, err
	}

	if prazo.Valid {
		v := prazo.String
		it.Prazo = &v
	}
	if dados.Valid && strings.TrimSpace(dados.String) != "" {
		it.Dados = []byte(dados.String)
	}

	return it, nil
}

func (r *Repository) Listar(ctx context.Context, projetoID, pluginID uint64) ([]Item, error) {
	rows, err := r.DB.QueryContext(ctx, selectItem+`
		WHERE i.projeto_id = ? AND i.plugin_id = ?
		ORDER BY FIELD(i.status, 'em_andamento', 'pendente', 'concluido', 'arquivado'),
		         FIELD(i.prioridade, 'alta', 'media', 'baixa'),
		         i.prazo IS NULL, i.prazo, i.id DESC
		LIMIT 500
	`, projetoID, pluginID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Item, 0, 32)

	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, it)
	}

	return lista, rows.Err()
}

func (r *Repository) Buscar(ctx context.Context, id uint64) (*Item, error) {
	it, err := scanItem(r.DB.QueryRowContext(ctx, selectItem+` WHERE i.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpx.NaoEncontrado("item")
	}
	if err != nil {
		return nil, err
	}

	return &it, nil
}

// prazo "" vira NULL. dados nil vira NULL. JSON vai como string (coluna JSON não aceita binário).
func valores(prazo string, dados []byte) (any, any) {
	var p, d any
	if prazo != "" {
		p = prazo
	}
	if len(dados) > 0 && string(dados) != "null" {
		d = string(dados)
	}
	return p, d
}

func (r *Repository) Criar(ctx context.Context, projetoID, pluginID uint64, titulo, descricao, prioridade, prazo string, dados []byte) (uint64, error) {
	p, d := valores(prazo, dados)

	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO plugin_itens (projeto_id, plugin_id, titulo, descricao, prioridade, prazo, dados)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?)
	`, projetoID, pluginID, titulo, descricao, prioridade, p, d)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) Atualizar(ctx context.Context, it *Item) error {
	prazo := ""
	if it.Prazo != nil {
		prazo = *it.Prazo
	}
	p, d := valores(prazo, it.Dados)

	_, err := r.DB.ExecContext(ctx, `
		UPDATE plugin_itens
		SET titulo = ?, descricao = NULLIF(?, ''), status = ?, prioridade = ?, prazo = ?, dados = ?
		WHERE id = ?
	`, it.Titulo, it.Descricao, it.Status, it.Prioridade, p, d, it.ID)
	return err
}

func (r *Repository) Excluir(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM plugin_itens WHERE id = ?`, id)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	return n > 0, err
}
