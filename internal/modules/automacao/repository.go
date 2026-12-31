package automacao

import (
	"context"
	"database/sql"
	"encoding/json"
)

type Gatilho struct {
	ID           uint64         `json:"id"`
	Evento       string         `json:"evento"`
	Acao         string         `json:"acao"`
	Descricao    string         `json:"descricao"`
	PluginSlug   string         `json:"plugin_destino"`
	TipoSlug     string         `json:"tipo_destino"`
	EtapaSlug    string         `json:"etapa"`
	Titulo       string         `json:"-"`
	Campos       map[string]any `json:"-"`
	Status       string         `json:"-"`
	CopiaValor   bool           `json:"-"`
	pluginID     uint64
	tipoID       uint64
	destinoCampo map[string]string // chave -> destino (dados|valor|data) do tipo de destino
}

type Repository struct{ DB *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{DB: db} }

func (r *Repository) Gatilhos(ctx context.Context) ([]Gatilho, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT g.id, g.evento, g.acao, g.descricao,
		       COALESCE(g.plugin_destino_id, 0), COALESCE(g.tipo_destino_id, 0),
		       COALESCE(p.slug, ''), COALESCE(t.slug, ''), COALESCE(g.etapa_slug, ''),
		       COALESCE(g.titulo_modelo, ''), g.campos_modelo, g.status_inicial, g.copia_valor
		FROM gatilhos g
		LEFT JOIN plugins p ON p.id = g.plugin_destino_id
		LEFT JOIN plugin_tipos t ON t.id = g.tipo_destino_id
		WHERE g.ativo = 1
		ORDER BY g.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []Gatilho{}
	for rows.Next() {
		var g Gatilho
		var campos sql.NullString
		var copia int
		if err := rows.Scan(&g.ID, &g.Evento, &g.Acao, &g.Descricao, &g.pluginID, &g.tipoID,
			&g.PluginSlug, &g.TipoSlug, &g.EtapaSlug, &g.Titulo, &campos, &g.Status, &copia); err != nil {
			return nil, err
		}
		g.CopiaValor = copia == 1
		g.Campos = map[string]any{}
		if campos.Valid && campos.String != "" {
			if err := json.Unmarshal([]byte(campos.String), &g.Campos); err != nil {
				g.Campos = map[string]any{}
			}
		}
		lista = append(lista, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	// destino de cada campo (para saber o que vai na coluna valor ou data_ref)
	cr, err := r.DB.QueryContext(ctx, `SELECT tipo_id, chave, destino FROM plugin_campos`)
	if err != nil {
		return nil, err
	}
	defer cr.Close()

	porTipo := map[uint64]map[string]string{}
	for cr.Next() {
		var tipoID uint64
		var chave, destino string
		if err := cr.Scan(&tipoID, &chave, &destino); err != nil {
			return nil, err
		}
		if porTipo[tipoID] == nil {
			porTipo[tipoID] = map[string]string{}
		}
		porTipo[tipoID][chave] = destino
	}
	if err := cr.Err(); err != nil {
		return nil, err
	}
	for i := range lista {
		lista[i].destinoCampo = porTipo[lista[i].tipoID]
	}

	return lista, nil
}

func (r *Repository) PluginLigado(ctx context.Context, projetoID, pluginID uint64) (bool, error) {
	var n int
	err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projeto_plugins WHERE projeto_id = ? AND plugin_id = ? AND ativo = 1`,
		projetoID, pluginID).Scan(&n)
	return n > 0, err
}

// Já existe uma sugestão igual esperando a pessoa? Evita encher a tela de repetidas.
func (r *Repository) JaSugerido(ctx context.Context, projetoID, tipoID uint64, titulo string) (bool, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM registros
		WHERE projeto_id = ? AND tipo_id = ? AND titulo = ? AND status IN ('sugerido', 'previsto')`,
		projetoID, tipoID, titulo).Scan(&n)
	return n > 0, err
}

func (r *Repository) InserirSugestao(ctx context.Context, projetoID uint64, g Gatilho, titulo string,
	valor *float64, data *string, dados map[string]any, origemEvento string, origemRegistro uint64) (uint64, error) {

	js, err := json.Marshal(dados)
	if err != nil {
		return 0, err
	}

	var v, d, or any
	if valor != nil {
		v = *valor
	}
	if data != nil {
		d = *data
	}
	if origemRegistro > 0 {
		or = origemRegistro
	}

	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO registros (projeto_id, plugin_id, tipo_id, titulo, status, valor, data_ref, dados, origem_evento, origem_registro_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projetoID, g.pluginID, g.tipoID, titulo, g.Status, v, d, string(js), origemEvento, or)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

// Só avança: se o projeto já está numa etapa igual ou mais adiante, não mexe.
func (r *Repository) AvancarEtapa(ctx context.Context, projetoID uint64, etapaSlug string) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE projetos
		SET etapa_id = (SELECT id FROM etapas WHERE slug = ?)
		WHERE id = ?
		  AND (SELECT ordem FROM etapas WHERE id = projetos.etapa_id) < (SELECT ordem FROM etapas WHERE slug = ?)`,
		etapaSlug, projetoID, etapaSlug)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
