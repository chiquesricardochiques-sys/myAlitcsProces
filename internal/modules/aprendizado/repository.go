package aprendizado

import (
	"context"
	"database/sql"
	"strings"
)

type Repository struct{ DB *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{DB: db} }

const dataSQL = `'%Y-%m-%d'`

func marcas(n int) string {
	if n <= 0 {
		return "NULL"
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func idsArgs(ids []uint64) []any {
	a := make([]any, len(ids))
	for i, v := range ids {
		a[i] = v
	}
	return a
}

func nullU(p *uint64) any {
	if p == nil || *p == 0 {
		return nil
	}
	return *p
}

// -------------------------------------------------
// Temas
// -------------------------------------------------

type temaRow struct {
	ID          uint64
	Nome        string
	Objetivo    string
	Motivo      string
	HorasSemana float64
	DiasSemana  int
	Numeracao   string
	Cor         int
	PaiID       *uint64
	ProjetoID   *uint64
	ProjetoNome string
}

const colunasTema = `t.id, t.nome, t.objetivo, COALESCE(t.motivo, ''), t.horas_semana, t.dias_semana, t.numeracao, t.cor,
	t.pai_id, t.projeto_id, COALESCE(p.nome, '')`

func scanTema(sc interface{ Scan(...any) error }) (temaRow, error) {
	var t temaRow
	var pai, proj sql.NullInt64
	err := sc.Scan(&t.ID, &t.Nome, &t.Objetivo, &t.Motivo, &t.HorasSemana, &t.DiasSemana, &t.Numeracao, &t.Cor, &pai, &proj, &t.ProjetoNome)
	if pai.Valid {
		v := uint64(pai.Int64)
		t.PaiID = &v
	}
	if proj.Valid {
		v := uint64(proj.Int64)
		t.ProjetoID = &v
	}
	return t, err
}

func (r *Repository) Temas(ctx context.Context, projetoID uint64) ([]temaRow, error) {
	q := `SELECT ` + colunasTema + ` FROM ap_temas t LEFT JOIN projetos p ON p.id = t.projeto_id`
	args := []any{}
	if projetoID > 0 {
		q += ` WHERE t.projeto_id = ?`
		args = append(args, projetoID)
	}
	q += ` ORDER BY t.id`

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []temaRow{}
	for rows.Next() {
		t, err := scanTema(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, t)
	}
	return lista, rows.Err()
}

func (r *Repository) Tema(ctx context.Context, id uint64) (*temaRow, error) {
	row := r.DB.QueryRowContext(ctx, `SELECT `+colunasTema+` FROM ap_temas t LEFT JOIN projetos p ON p.id = t.projeto_id WHERE t.id = ?`, id)
	t, err := scanTema(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) InserirTema(ctx context.Context, tx *sql.Tx, in temaRow) (uint64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO ap_temas (nome, objetivo, motivo, horas_semana, dias_semana, numeracao, cor, pai_id, projeto_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Nome, in.Objetivo, in.Motivo, in.HorasSemana, in.DiasSemana, in.Numeracao, in.Cor, nullU(in.PaiID), nullU(in.ProjetoID))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) AtualizarTema(ctx context.Context, t temaRow) error {
	_, err := r.DB.ExecContext(ctx, `
		UPDATE ap_temas SET nome = ?, objetivo = ?, motivo = ?, horas_semana = ?, dias_semana = ?,
		       numeracao = ?, cor = ?, pai_id = ?, projeto_id = ? WHERE id = ?`,
		t.Nome, t.Objetivo, t.Motivo, t.HorasSemana, t.DiasSemana, t.Numeracao, t.Cor, nullU(t.PaiID), nullU(t.ProjetoID), t.ID)
	return err
}

func (r *Repository) ExcluirTema(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM ap_temas WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) ProjetoExiste(ctx context.Context, id uint64) (bool, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM projetos WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

func (r *Repository) TemaExiste(ctx context.Context, id uint64) (bool, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM ap_temas WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

// -------------------------------------------------
// Estrutura (blocos, tópicos, itens) de vários temas de uma vez
// -------------------------------------------------

type estrutura struct {
	Blocos  map[uint64][]*Bloco // tema_id -> blocos em ordem
	Topicos map[uint64]*Topico  // topico_id
}

func (r *Repository) Estrutura(ctx context.Context, temaIDs []uint64) (*estrutura, error) {
	e := &estrutura{Blocos: map[uint64][]*Bloco{}, Topicos: map[uint64]*Topico{}}
	if len(temaIDs) == 0 {
		return e, nil
	}
	in := marcas(len(temaIDs))
	args := idsArgs(temaIDs)

	porBloco := map[uint64]*Bloco{}

	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, tema_id, nome, repete, ordem, COALESCE(rod_ultimo_id, 0), COALESCE(DATE_FORMAT(rod_semana, `+dataSQL+`), '')
		FROM ap_blocos WHERE tema_id IN (`+in+`) ORDER BY tema_id, ordem, id`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var b Bloco
		var temaID uint64
		if err := rows.Scan(&b.ID, &temaID, &b.Nome, &b.Repete, &b.ordem, &b.rodUltimo, &b.rodSemana); err != nil {
			rows.Close()
			return nil, err
		}
		b.Topicos = []Topico{}
		bp := &b
		e.Blocos[temaID] = append(e.Blocos[temaID], bp)
		porBloco[b.ID] = bp
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	tops, err := r.DB.QueryContext(ctx, `
		SELECT id, bloco_id, nome, motivo, peso, divisao, concluido, pulado, depende_id,
		       COALESCE(DATE_FORMAT(item_semana, `+dataSQL+`), '')
		FROM ap_topicos WHERE tema_id IN (`+in+`) ORDER BY bloco_id, ordem, id`, args...)
	if err != nil {
		return nil, err
	}
	ordemTop := []*Topico{}
	for tops.Next() {
		var x Topico
		var conc, pul int
		var dep sql.NullInt64
		if err := tops.Scan(&x.ID, &x.BlocoID, &x.Nome, &x.Motivo, &x.Peso, &x.Divisao, &conc, &pul, &dep, &x.itemSemana); err != nil {
			tops.Close()
			return nil, err
		}
		x.Concluido, x.Pulado = conc == 1, pul == 1
		if dep.Valid {
			v := uint64(dep.Int64)
			x.DependeID = &v
		}
		x.Itens = []Item{}
		xp := &x
		e.Topicos[x.ID] = xp
		ordemTop = append(ordemTop, xp)
	}
	if err := tops.Close(); err != nil {
		return nil, err
	}

	if len(ordemTop) > 0 {
		ids := make([]uint64, len(ordemTop))
		for i, x := range ordemTop {
			ids[i] = x.ID
		}
		its, err := r.DB.QueryContext(ctx, `SELECT id, topico_id, texto, ok FROM ap_itens WHERE topico_id IN (`+marcas(len(ids))+`) ORDER BY topico_id, ordem, id`, idsArgs(ids)...)
		if err != nil {
			return nil, err
		}
		for its.Next() {
			var it Item
			var topID uint64
			var ok int
			if err := its.Scan(&it.ID, &topID, &it.Texto, &ok); err != nil {
				its.Close()
				return nil, err
			}
			it.Ok = ok == 1
			if x := e.Topicos[topID]; x != nil {
				x.Itens = append(x.Itens, it)
			}
		}
		if err := its.Close(); err != nil {
			return nil, err
		}
	}

	// ligação tópico -> bloco (na ordem do banco)
	for _, x := range ordemTop {
		if b := porBloco[x.BlocoID]; b != nil {
			b.Topicos = append(b.Topicos, *x)
		}
	}
	return e, nil
}

// -------------------------------------------------
// Blocos, tópicos e itens (escrita)
// -------------------------------------------------

func (r *Repository) ProximaOrdemBloco(ctx context.Context, temaID uint64) (int, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(ordem), -1) + 1 FROM ap_blocos WHERE tema_id = ?`, temaID).Scan(&n)
	return n, err
}

func (r *Repository) InserirBloco(ctx context.Context, tx *sql.Tx, temaID uint64, nome, repete string, ordem int) (uint64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO ap_blocos (tema_id, nome, repete, ordem) VALUES (?, ?, ?, ?)`, temaID, nome, repete, ordem)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) BlocoDoTema(ctx context.Context, id uint64) (temaID uint64, repete string, ok bool, err error) {
	err = r.DB.QueryRowContext(ctx, `SELECT tema_id, repete FROM ap_blocos WHERE id = ?`, id).Scan(&temaID, &repete)
	if err == sql.ErrNoRows {
		return 0, "", false, nil
	}
	return temaID, repete, err == nil, err
}

func (r *Repository) AtualizarBloco(ctx context.Context, id uint64, nome, repete string) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE ap_blocos SET nome = ?, repete = ? WHERE id = ?`, nome, repete, id)
	return err
}

func (r *Repository) ExcluirBloco(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM ap_blocos WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) MarcarVez(ctx context.Context, blocoID, topicoID uint64, semana string) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE ap_blocos SET rod_ultimo_id = ?, rod_semana = ? WHERE id = ?`, topicoID, semana, blocoID)
	return err
}

func (r *Repository) InserirTopico(ctx context.Context, q interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, temaID, blocoID uint64, nome, motivo string, peso, divisao, ordem int) (uint64, error) {
	res, err := q.ExecContext(ctx, `
		INSERT INTO ap_topicos (tema_id, bloco_id, nome, motivo, peso, divisao, ordem) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		temaID, blocoID, nome, motivo, peso, divisao, ordem)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) ProximaOrdemTopico(ctx context.Context, blocoID uint64) (int, error) {
	var n int
	err := r.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(ordem), -1) + 1 FROM ap_topicos WHERE bloco_id = ?`, blocoID).Scan(&n)
	return n, err
}

type topicoRow struct {
	ID, TemaID, BlocoID uint64
	Nome, Motivo        string
	Peso, Divisao       int
	Concluido, Pulado   bool
	DependeID           uint64
	ItemSemana          string
}

func (r *Repository) Topico(ctx context.Context, id uint64) (*topicoRow, error) {
	var t topicoRow
	var c, p int
	var dep sql.NullInt64
	err := r.DB.QueryRowContext(ctx, `
		SELECT id, tema_id, bloco_id, nome, motivo, peso, divisao, concluido, pulado, depende_id,
		       COALESCE(DATE_FORMAT(item_semana, `+dataSQL+`), '')
		FROM ap_topicos WHERE id = ?`, id).Scan(&t.ID, &t.TemaID, &t.BlocoID, &t.Nome, &t.Motivo, &t.Peso, &t.Divisao, &c, &p, &dep, &t.ItemSemana)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	t.Concluido, t.Pulado = c == 1, p == 1
	if dep.Valid {
		t.DependeID = uint64(dep.Int64)
	}
	return &t, err
}

func (r *Repository) AtualizarTopico(ctx context.Context, t topicoRow) error {
	var dep any
	if t.DependeID > 0 {
		dep = t.DependeID
	}
	_, err := r.DB.ExecContext(ctx, `
		UPDATE ap_topicos SET bloco_id = ?, nome = ?, motivo = ?, peso = ?, divisao = ?, concluido = ?, pulado = ?, depende_id = ? WHERE id = ?`,
		t.BlocoID, t.Nome, t.Motivo, t.Peso, t.Divisao, t.Concluido, t.Pulado, dep, t.ID)
	return err
}

func (r *Repository) ExcluirTopico(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM ap_topicos WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) ReiniciarItens(ctx context.Context, topicoID uint64, semana string) error {
	if _, err := r.DB.ExecContext(ctx, `UPDATE ap_itens SET ok = 0 WHERE topico_id = ?`, topicoID); err != nil {
		return err
	}
	_, err := r.DB.ExecContext(ctx, `UPDATE ap_topicos SET item_semana = ? WHERE id = ?`, semana, topicoID)
	return err
}

func (r *Repository) InserirItem(ctx context.Context, topicoID uint64, texto string) (uint64, error) {
	var ordem int
	if err := r.DB.QueryRowContext(ctx, `SELECT COALESCE(MAX(ordem), -1) + 1 FROM ap_itens WHERE topico_id = ?`, topicoID).Scan(&ordem); err != nil {
		return 0, err
	}
	res, err := r.DB.ExecContext(ctx, `INSERT INTO ap_itens (topico_id, texto, ordem) VALUES (?, ?, ?)`, topicoID, texto, ordem)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) Item(ctx context.Context, id uint64) (topicoID uint64, texto string, ok bool, found bool, err error) {
	var o int
	err = r.DB.QueryRowContext(ctx, `SELECT topico_id, texto, ok FROM ap_itens WHERE id = ?`, id).Scan(&topicoID, &texto, &o)
	if err == sql.ErrNoRows {
		return 0, "", false, false, nil
	}
	return topicoID, texto, o == 1, err == nil, err
}

func (r *Repository) AtualizarItem(ctx context.Context, id uint64, texto string, ok bool) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE ap_itens SET texto = ?, ok = ? WHERE id = ?`, texto, ok, id)
	return err
}

func (r *Repository) ExcluirItem(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM ap_itens WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// -------------------------------------------------
// Valor: perguntas, encontros, notas, diário
// -------------------------------------------------

func (r *Repository) Perguntas(ctx context.Context, temaID uint64) (map[string]string, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT chave, resposta FROM ap_perguntas WHERE tema_id = ?`, temaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		m[k] = v
	}
	return m, rows.Err()
}

func (r *Repository) SalvarPergunta(ctx context.Context, temaID uint64, chave, resposta string) error {
	if strings.TrimSpace(resposta) == "" {
		_, err := r.DB.ExecContext(ctx, `DELETE FROM ap_perguntas WHERE tema_id = ? AND chave = ?`, temaID, chave)
		return err
	}
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO ap_perguntas (tema_id, chave, resposta) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE resposta = VALUES(resposta)`, temaID, chave, resposta)
	return err
}

func (r *Repository) InserirEncontro(ctx context.Context, tx *sql.Tx, temaID uint64, tipo, data string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO ap_encontros (tema_id, tipo, data) VALUES (?, ?, ?)`, temaID, tipo, data)
	return err
}

func (r *Repository) Encontros(ctx context.Context, temaIDs []uint64) (map[uint64][]Encontro, error) {
	out := map[uint64][]Encontro{}
	if len(temaIDs) == 0 {
		return out, nil
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT tema_id, tipo, DATE_FORMAT(data, `+dataSQL+`), DATE_FORMAT(feito_em, `+dataSQL+`)
		FROM ap_encontros WHERE tema_id IN (`+marcas(len(temaIDs))+`) ORDER BY tema_id, FIELD(tipo, 'e', 'r', 'c')`, idsArgs(temaIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var e Encontro
		var feito sql.NullString
		if err := rows.Scan(&id, &e.Tipo, &e.Data, &feito); err != nil {
			return nil, err
		}
		if feito.Valid {
			v := feito.String
			e.FeitoEm = &v
		}
		out[id] = append(out[id], e)
	}
	return out, rows.Err()
}

func (r *Repository) ConcluirEncontro(ctx context.Context, temaID uint64, tipo, hoje string) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `UPDATE ap_encontros SET feito_em = ? WHERE tema_id = ? AND tipo = ? AND feito_em IS NULL`, hoje, temaID, tipo)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) RemarcarEncontro(ctx context.Context, temaID uint64, tipo, data string) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `UPDATE ap_encontros SET data = ? WHERE tema_id = ? AND tipo = ?`, data, temaID, tipo)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) InserirNota(ctx context.Context, temaID uint64, tipo string, nota int, data string) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO ap_notas (tema_id, tipo, nota, data) VALUES (?, ?, ?, ?)`, temaID, tipo, nota, data)
	return err
}

func (r *Repository) Notas(ctx context.Context, temaIDs []uint64) (map[uint64][]Nota, error) {
	out := map[uint64][]Nota{}
	if len(temaIDs) == 0 {
		return out, nil
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT tema_id, tipo, nota, DATE_FORMAT(data, `+dataSQL+`) FROM ap_notas
		WHERE tema_id IN (`+marcas(len(temaIDs))+`) ORDER BY tema_id, id`, idsArgs(temaIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var n Nota
		if err := rows.Scan(&id, &n.Tipo, &n.Nota, &n.Data); err != nil {
			return nil, err
		}
		out[id] = append(out[id], n)
	}
	return out, rows.Err()
}

func (r *Repository) InserirDiario(ctx context.Context, temaID uint64, tipo, pergunta, texto, data string) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO ap_diario (tema_id, tipo, pergunta, texto, data) VALUES (?, ?, ?, ?, ?)`, temaID, tipo, pergunta, texto, data)
	return err
}

func (r *Repository) Diario(ctx context.Context, temaID uint64) ([]Diario, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, tipo, pergunta, texto, DATE_FORMAT(data, `+dataSQL+`) FROM ap_diario
		WHERE tema_id = ? ORDER BY id DESC LIMIT 100`, temaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lista := []Diario{}
	for rows.Next() {
		var d Diario
		if err := rows.Scan(&d.ID, &d.Tipo, &d.Pergunta, &d.Texto, &d.Data); err != nil {
			return nil, err
		}
		lista = append(lista, d)
	}
	return lista, rows.Err()
}

// -------------------------------------------------
// Sessões
// -------------------------------------------------

func (r *Repository) InserirSessao(ctx context.Context, temaID uint64, topicoID *uint64, minutos int, data string) (uint64, error) {
	res, err := r.DB.ExecContext(ctx, `INSERT INTO ap_sessoes (tema_id, topico_id, minutos, data) VALUES (?, ?, ?, ?)`, temaID, nullU(topicoID), minutos, data)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) Sessoes(ctx context.Context, temaID uint64) ([]Sessao, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, topico_id, minutos, DATE_FORMAT(data, `+dataSQL+`) FROM ap_sessoes
		WHERE tema_id = ? ORDER BY id DESC LIMIT 30`, temaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lista := []Sessao{}
	for rows.Next() {
		var s Sessao
		var top sql.NullInt64
		if err := rows.Scan(&s.ID, &top, &s.Minutos, &s.Data); err != nil {
			return nil, err
		}
		if top.Valid {
			v := uint64(top.Int64)
			s.TopicoID = &v
		}
		lista = append(lista, s)
	}
	return lista, rows.Err()
}

// minutos estudados por tema desde "desde" (inclusive)
func (r *Repository) MinutosPorTema(ctx context.Context, desde string) (map[uint64]int, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT tema_id, CAST(SUM(minutos) AS SIGNED) FROM ap_sessoes WHERE data >= ? GROUP BY tema_id`, desde)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[uint64]int{}
	for rows.Next() {
		var id uint64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		m[id] = n
	}
	return m, rows.Err()
}

type diaMin struct {
	Data    string
	Minutos int
	Sessoes int
}

func (r *Repository) MinutosPorDia(ctx context.Context, desde string) ([]diaMin, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT DATE_FORMAT(data, `+dataSQL+`), CAST(SUM(minutos) AS SIGNED), COUNT(*) FROM ap_sessoes
		WHERE data >= ? GROUP BY data ORDER BY data`, desde)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lista := []diaMin{}
	for rows.Next() {
		var d diaMin
		if err := rows.Scan(&d.Data, &d.Minutos, &d.Sessoes); err != nil {
			return nil, err
		}
		lista = append(lista, d)
	}
	return lista, rows.Err()
}

// -------------------------------------------------
// Grade
// -------------------------------------------------

type gradeRow struct {
	ID         uint64
	TemaID     uint64
	TemaNome   string
	Cor        int
	TopicoID   *uint64
	TopicoNome string
	Data       string // fixa ("" se semanal)
	DiaSemana  int
	APartir    string
	InicioMin  int
	DuracaoMin int
}

func (r *Repository) Grade(ctx context.Context, temaID uint64) ([]gradeRow, error) {
	q := `
		SELECT g.id, g.tema_id, t.nome, t.cor, g.topico_id, COALESCE(x.nome, ''),
		       COALESCE(DATE_FORMAT(g.data, ` + dataSQL + `), ''), COALESCE(g.dia_semana, 0),
		       COALESCE(DATE_FORMAT(g.a_partir, ` + dataSQL + `), ''), g.inicio_min, g.duracao_min
		FROM ap_grade g
		JOIN ap_temas t ON t.id = g.tema_id
		LEFT JOIN ap_topicos x ON x.id = g.topico_id`
	args := []any{}
	if temaID > 0 {
		q += ` WHERE g.tema_id = ?`
		args = append(args, temaID)
	}
	q += ` ORDER BY g.inicio_min, g.id`

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := []gradeRow{}
	for rows.Next() {
		var g gradeRow
		var top sql.NullInt64
		if err := rows.Scan(&g.ID, &g.TemaID, &g.TemaNome, &g.Cor, &top, &g.TopicoNome, &g.Data, &g.DiaSemana, &g.APartir, &g.InicioMin, &g.DuracaoMin); err != nil {
			return nil, err
		}
		if top.Valid {
			v := uint64(top.Int64)
			g.TopicoID = &v
		}
		lista = append(lista, g)
	}
	return lista, rows.Err()
}

func (r *Repository) GradeUm(ctx context.Context, id uint64) (*gradeRow, error) {
	todos, err := r.Grade(ctx, 0)
	if err != nil {
		return nil, err
	}
	for i := range todos {
		if todos[i].ID == id {
			return &todos[i], nil
		}
	}
	return nil, nil
}

// marcas (feito/pulado) de vários horários num intervalo
func (r *Repository) Marcas(ctx context.Context, de, ate string) (map[string]bool, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT grade_id, DATE_FORMAT(data, `+dataSQL+`), tipo FROM ap_grade_marcas WHERE data BETWEEN ? AND ?`, de, ate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]bool{}
	for rows.Next() {
		var id uint64
		var d, t string
		if err := rows.Scan(&id, &d, &t); err != nil {
			return nil, err
		}
		m[strings.Join([]string{uitoa(id), d, t}, "|")] = true
	}
	return m, rows.Err()
}

func uitoa(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}

func (r *Repository) InserirGrade(ctx context.Context, g gradeRow) (uint64, error) {
	var data, dia, aPartir any
	if g.Data != "" {
		data = g.Data
	} else {
		dia, aPartir = g.DiaSemana, g.APartir
	}
	res, err := r.DB.ExecContext(ctx, `
		INSERT INTO ap_grade (tema_id, topico_id, data, dia_semana, a_partir, inicio_min, duracao_min) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		g.TemaID, nullU(g.TopicoID), data, dia, aPartir, g.InicioMin, g.DuracaoMin)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (r *Repository) AtualizarGrade(ctx context.Context, g gradeRow) error {
	var data, dia, aPartir any
	if g.Data != "" {
		data = g.Data
	} else {
		dia, aPartir = g.DiaSemana, g.APartir
	}
	_, err := r.DB.ExecContext(ctx, `
		UPDATE ap_grade SET tema_id = ?, topico_id = ?, data = ?, dia_semana = ?, a_partir = ?, inicio_min = ?, duracao_min = ? WHERE id = ?`,
		g.TemaID, nullU(g.TopicoID), data, dia, aPartir, g.InicioMin, g.DuracaoMin, g.ID)
	return err
}

func (r *Repository) ExcluirGrade(ctx context.Context, id uint64) (bool, error) {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM ap_grade WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *Repository) Marcar(ctx context.Context, gradeID uint64, data, tipo string, ativo bool) error {
	if ativo {
		_, err := r.DB.ExecContext(ctx, `INSERT IGNORE INTO ap_grade_marcas (grade_id, data, tipo) VALUES (?, ?, ?)`, gradeID, data, tipo)
		return err
	}
	_, err := r.DB.ExecContext(ctx, `DELETE FROM ap_grade_marcas WHERE grade_id = ? AND data = ? AND tipo = ?`, gradeID, data, tipo)
	return err
}
