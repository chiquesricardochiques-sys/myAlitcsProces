package registros

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository { return &Repository{DB: db} }

// -------------------------------------------------
// Definições
// -------------------------------------------------

func (r *Repository) CarregarDefs(ctx context.Context) (*defs, error) {
	d := &defs{
		plugins:      map[string]PluginInfo{},
		pluginID:     map[string]uint64{},
		pluginSlug:   map[uint64]string{},
		tipos:        map[uint64]*Tipo{},
		tiposDoPlug:  map[uint64][]*Tipo{},
		tipoPorSlug:  map[string]map[string]*Tipo{},
		indicadores:  map[uint64][]IndicadorDef{},
		eventosTipo:  map[uint64][]EventoDef{},
		eventosPlug:  map[uint64][]EventoDef{},
		escutaPlugin: map[uint64][]Escuta{},
	}

	// plugins
	rows, err := r.DB.QueryContext(ctx, `SELECT id, slug, nome, COALESCE(descricao, ''), icone, cor, grupo FROM plugins ORDER BY ordem`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id uint64
		var p PluginInfo
		if err := rows.Scan(&id, &p.Slug, &p.Nome, &p.Descricao, &p.Icone, &p.Cor, &p.Grupo); err != nil {
			rows.Close()
			return nil, err
		}
		d.plugins[p.Slug] = p
		d.pluginID[p.Slug] = id
		d.pluginSlug[id] = p.Slug
		d.tipoPorSlug[p.Slug] = map[string]*Tipo{}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	// tipos
	rows, err = r.DB.QueryContext(ctx, `
		SELECT t.id, t.plugin_id, t.slug, t.nome, t.nome_plural, COALESCE(t.pai_id, 0), t.nivel,
		       t.status_lista, t.status_padrao, t.privado
		FROM plugin_tipos t ORDER BY t.plugin_id, t.ordem`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var t Tipo
		var pluginID uint64
		var lista string
		var privado int
		if err := rows.Scan(&t.ID, &pluginID, &t.Slug, &t.Nome, &t.NomePlural, &t.paiID, &t.Nivel, &lista, &t.StatusPadrao, &privado); err != nil {
			rows.Close()
			return nil, err
		}
		if err := json.Unmarshal([]byte(lista), &t.StatusLista); err != nil {
			rows.Close()
			return nil, err
		}
		t.Privado = privado == 1
		t.Campos = []Campo{}
		tp := t
		d.tipos[t.ID] = &tp
		d.tiposDoPlug[pluginID] = append(d.tiposDoPlug[pluginID], &tp)
		d.tipoPorSlug[d.pluginSlug[pluginID]][t.Slug] = &tp
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for _, t := range d.tipos {
		if t.paiID != 0 {
			if pai, ok := d.tipos[t.paiID]; ok {
				t.Pai = pai.Slug
			}
		}
	}

	// campos
	rows, err = r.DB.QueryContext(ctx, `
		SELECT tipo_id, chave, rotulo, tipo, opcoes, obrigatorio, ordem, destino
		FROM plugin_campos ORDER BY tipo_id, ordem`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var tipoID uint64
		var c Campo
		var opcoes sql.NullString
		var obrig int
		if err := rows.Scan(&tipoID, &c.Chave, &c.Rotulo, &c.Tipo, &opcoes, &obrig, &c.Ordem, &c.Destino); err != nil {
			rows.Close()
			return nil, err
		}
		c.Obrigatorio = obrig == 1
		c.Opcoes = []string{}
		if opcoes.Valid && opcoes.String != "" {
			if err := json.Unmarshal([]byte(opcoes.String), &c.Opcoes); err != nil {
				rows.Close()
				return nil, err
			}
		}
		if t, ok := d.tipos[tipoID]; ok {
			t.Campos = append(t.Campos, c)
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	// indicadores
	rows, err = r.DB.QueryContext(ctx, `
		SELECT id, plugin_id, tipo_id, slug, nome, calculo, COALESCE(filtro_status, ''), formato
		FROM plugin_indicadores ORDER BY plugin_id, ordem`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pluginID uint64
		var x IndicadorDef
		var filtro string
		if err := rows.Scan(&x.ID, &pluginID, &x.TipoID, &x.Slug, &x.Nome, &x.Calculo, &filtro, &x.Formato); err != nil {
			rows.Close()
			return nil, err
		}
		for _, f := range strings.Split(filtro, ",") {
			if f = strings.TrimSpace(f); f != "" {
				x.FiltroStatus = append(x.FiltroStatus, f)
			}
		}
		d.indicadores[pluginID] = append(d.indicadores[pluginID], x)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	// eventos
	rows, err = r.DB.QueryContext(ctx, `
		SELECT id, plugin_id, tipo_id, evento, nome, quando, COALESCE(status_valor, ''),
		       COALESCE(exige_campo, ''), COALESCE(exige_valor, '')
		FROM plugin_eventos ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pluginID uint64
		var e EventoDef
		if err := rows.Scan(&e.ID, &pluginID, &e.TipoID, &e.Evento, &e.Nome, &e.Quando, &e.StatusValor, &e.ExigeCampo, &e.ExigeValor); err != nil {
			rows.Close()
			return nil, err
		}
		d.eventosTipo[e.TipoID] = append(d.eventosTipo[e.TipoID], e)
		d.eventosPlug[pluginID] = append(d.eventosPlug[pluginID], e)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	// o que cada plugin escuta
	rows, err = r.DB.QueryContext(ctx, `
		SELECT plugin_destino_id, evento, descricao FROM gatilhos
		WHERE ativo = 1 AND plugin_destino_id IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pluginID uint64
		var e Escuta
		if err := rows.Scan(&pluginID, &e.Evento, &e.Descricao); err != nil {
			rows.Close()
			return nil, err
		}
		d.escutaPlugin[pluginID] = append(d.escutaPlugin[pluginID], e)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	d.carregado = timeNow()
	return d, nil
}

// -------------------------------------------------
// Projeto / plugin ligado
// -------------------------------------------------

func (r *Repository) ProjetoExiste(ctx context.Context, id uint64) (bool, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM projetos WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

func (r *Repository) PluginLigado(ctx context.Context, projetoID, pluginID uint64) (bool, error) {
	var n int
	err := r.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projeto_plugins WHERE projeto_id = ? AND plugin_id = ? AND ativo = 1`,
		projetoID, pluginID).Scan(&n)
	return n > 0, err
}

type ligacao struct {
	Slug  string
	Tipo  string
	Pct   int
	Ativo bool
}

// Relações de saída do plugin, já com o pct, e se cada vizinho está ligado ao projeto.
func (r *Repository) Relacionados(ctx context.Context, projetoID, pluginID uint64) ([]ligacao, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT pd.slug, rl.tipo, rl.pct,
		       EXISTS(SELECT 1 FROM projeto_plugins pp
		              WHERE pp.projeto_id = ? AND pp.plugin_id = rl.destino_id AND pp.ativo = 1)
		FROM plugin_relacoes rl
		JOIN plugins pd ON pd.id = rl.destino_id
		WHERE rl.origem_id = ?
		ORDER BY rl.pct DESC, pd.ordem`, projetoID, pluginID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []ligacao{}
	for rows.Next() {
		var l ligacao
		var ativo int
		if err := rows.Scan(&l.Slug, &l.Tipo, &l.Pct, &ativo); err != nil {
			return nil, err
		}
		l.Ativo = ativo == 1
		lista = append(lista, l)
	}
	return lista, rows.Err()
}

// -------------------------------------------------
// Registros
// -------------------------------------------------

const colunasRegistro = `r.id, r.projeto_id, r.plugin_id, r.tipo_id, r.pai_id, r.titulo, r.status, r.valor,
	DATE_FORMAT(r.data_ref, '%Y-%m-%d'), r.dados, r.origem_evento, r.origem_registro_id, r.criado_em, r.atualizado_em`

func scanRegistro(sc interface{ Scan(...any) error }, extra ...any) (*Registro, error) {
	var x Registro
	var pai, origemReg sql.NullInt64
	var valor sql.NullFloat64
	var data, dados, origemEv sql.NullString

	dest := append([]any{&x.ID, &x.ProjetoID, &x.pluginID, &x.tipoID, &pai, &x.Titulo, &x.Status, &valor,
		&data, &dados, &origemEv, &origemReg, &x.CriadoEm, &x.AtualizadoEm}, extra...)
	if err := sc.Scan(dest...); err != nil {
		return nil, err
	}

	if pai.Valid {
		v := uint64(pai.Int64)
		x.PaiID = &v
	}
	if valor.Valid {
		v := valor.Float64
		x.Valor = &v
	}
	if data.Valid {
		v := data.String
		x.DataRef = &v
	}
	if origemEv.Valid {
		x.OrigemEvento = origemEv.String
	}
	if origemReg.Valid {
		v := uint64(origemReg.Int64)
		x.OrigemRegistroID = &v
	}

	x.dados = map[string]any{}
	if dados.Valid && strings.TrimSpace(dados.String) != "" {
		if err := json.Unmarshal([]byte(dados.String), &x.dados); err != nil {
			x.dados = map[string]any{}
		}
	}

	return &x, nil
}

const limiteRegistros = 2000

func (r *Repository) ListarDoPlugin(ctx context.Context, projetoID, pluginID uint64) ([]*Registro, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT `+colunasRegistro+`
		FROM registros r
		WHERE r.projeto_id = ? AND r.plugin_id = ?
		ORDER BY r.id
		LIMIT ?`, projetoID, pluginID, limiteRegistros)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []*Registro{}
	for rows.Next() {
		x, err := scanRegistro(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, x)
	}
	return lista, rows.Err()
}

func (r *Repository) Pendentes(ctx context.Context, projetoID uint64) ([]*Registro, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT `+colunasRegistro+`
		FROM registros r
		JOIN projeto_plugins pp ON pp.projeto_id = r.projeto_id AND pp.plugin_id = r.plugin_id AND pp.ativo = 1
		WHERE r.projeto_id = ? AND r.status IN ('sugerido', 'previsto')
		ORDER BY r.id DESC
		LIMIT 200`, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []*Registro{}
	for rows.Next() {
		x, err := scanRegistro(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, x)
	}
	return lista, rows.Err()
}

func (r *Repository) Buscar(ctx context.Context, id uint64) (*Registro, error) {
	row := r.DB.QueryRowContext(ctx, `SELECT `+colunasRegistro+` FROM registros r WHERE r.id = ?`, id)
	x, err := scanRegistro(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return x, err
}

func (r *Repository) Inserir(ctx context.Context, x *Registro) (uint64, error) {
	dados, err := json.Marshal(x.dados)
	if err != nil {
		return 0, err
	}

	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO registros (projeto_id, plugin_id, tipo_id, pai_id, titulo, status, valor, data_ref, dados)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		x.ProjetoID, x.pluginID, x.tipoID, ptrUint(x.PaiID), x.Titulo, x.Status, ptrFloat(x.Valor), ptrStr(x.DataRef), string(dados))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) Atualizar(ctx context.Context, x *Registro) error {
	dados, err := json.Marshal(x.dados)
	if err != nil {
		return err
	}

	_, err = r.DB.ExecContext(ctx, `
		UPDATE registros SET titulo = ?, status = ?, valor = ?, data_ref = ?, dados = ? WHERE id = ?`,
		x.Titulo, x.Status, ptrFloat(x.Valor), ptrStr(x.DataRef), string(dados), x.ID)
	return err
}

func (r *Repository) Excluir(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM registros WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// -------------------------------------------------
// Indicadores (calculados no banco)
// -------------------------------------------------

func (r *Repository) Indicador(ctx context.Context, projetoID uint64, x IndicadorDef) (float64, error) {
	args := []any{projetoID, x.TipoID}
	base := ` FROM registros WHERE projeto_id = ? AND tipo_id = ?`
	semPendentes := ` AND status NOT IN ('sugerido', 'previsto')`

	filtro := ""
	if len(x.FiltroStatus) > 0 {
		marcas := make([]string, len(x.FiltroStatus))
		for i, f := range x.FiltroStatus {
			marcas[i] = "?"
			args = append(args, f)
		}
		filtro = ` AND status IN (` + strings.Join(marcas, ",") + `)`
	} else {
		filtro = semPendentes
	}

	var query string
	switch x.Calculo {
	case "contagem":
		query = `SELECT COUNT(*)` + base + filtro
	case "soma":
		query = `SELECT COALESCE(SUM(valor), 0)` + base + filtro
	case "media":
		query = `SELECT COALESCE(AVG(valor), 0)` + base + filtro
	case "percentual":
		// parte dos registros (já ativos) que está no filtro
		marcas := make([]string, len(x.FiltroStatus))
		parte := []any{}
		for i, f := range x.FiltroStatus {
			marcas[i] = "?"
			parte = append(parte, f)
		}
		dentro := "0"
		if len(marcas) > 0 {
			dentro = `status IN (` + strings.Join(marcas, ",") + `)`
		}
		query = `SELECT COALESCE(100 * SUM(` + dentro + `) / NULLIF(COUNT(*), 0), 0)` + base + semPendentes
		args = append([]any{}, parte...)
		args = append(args, projetoID, x.TipoID)
	default:
		return 0, nil
	}

	var v float64
	if err := r.DB.QueryRowContext(ctx, query, args...).Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}

// -------------------------------------------------
// utilidades
// -------------------------------------------------

func ptrUint(p *uint64) any {
	if p == nil {
		return nil
	}
	return *p
}

func ptrFloat(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func ptrStr(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}
