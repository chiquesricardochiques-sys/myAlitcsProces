package competencias

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"time"

	"gestor-api/internal/httpx"
)

type Service struct {
	db    *sql.DB
	agora func() time.Time
}

func NewService(db *sql.DB) *Service { return &Service{db: db, agora: time.Now} }

func (s *Service) hoje() string { return s.agora().Format(layout) }

func arred(v float64) float64 { return float64(int(v*10+0.5)) / 10 }

// -------------------------------------------------
// Visão geral: áreas, competências, notas, revisão
// -------------------------------------------------

func (s *Service) Visao(ctx context.Context) (*Visao, error) {
	hoje := s.hoje()

	areas := []Area{}
	idx := map[uint64]int{}
	rows, err := s.db.QueryContext(ctx, `SELECT id, nome, icone, cor FROM cp_areas ORDER BY ordem, id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.ID, &a.Nome, &a.Icone, &a.Cor); err != nil {
			rows.Close()
			return nil, err
		}
		a.Competencias = []Competencia{}
		idx[a.ID] = len(areas)
		areas = append(areas, a)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	// histórico de avaliações por competência (mais antigas primeiro)
	hist := map[uint64][]Ponto{}
	ar, err := s.db.QueryContext(ctx, `
		SELECT competencia_id, nota, DATE_FORMAT(data, '%Y-%m-%d'), COALESCE(obs, '') FROM cp_avaliacoes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for ar.Next() {
		var id uint64
		var p Ponto
		if err := ar.Scan(&id, &p.Nota, &p.Data, &p.Obs); err != nil {
			ar.Close()
			return nil, err
		}
		hist[id] = append(hist[id], p)
	}
	if err := ar.Close(); err != nil {
		return nil, err
	}

	// onde cada competência pesa
	usos := map[uint64][]UsoPlugin{}
	ur, err := s.db.QueryContext(ctx, `
		SELECT w.competencia_id, p.slug, p.nome, p.icone, p.cor, w.pct
		FROM cp_plugin_pesos w JOIN plugins p ON p.slug = w.plugin_slug
		ORDER BY w.competencia_id, w.pct DESC, p.ordem`)
	if err != nil {
		return nil, err
	}
	for ur.Next() {
		var id uint64
		var u UsoPlugin
		if err := ur.Scan(&id, &u.Slug, &u.Nome, &u.Icone, &u.Cor, &u.Pct); err != nil {
			ur.Close()
			return nil, err
		}
		usos[id] = append(usos[id], u)
	}
	if err := ur.Close(); err != nil {
		return nil, err
	}

	cr, err := s.db.QueryContext(ctx, `
		SELECT id, area_id, nome, descricao, pratica, padrao, meta, revisao_dias, tema_id
		FROM cp_competencias ORDER BY area_id, ordem, id`)
	if err != nil {
		return nil, err
	}
	var todas []*Competencia
	for cr.Next() {
		var c Competencia
		var padrao int
		var tema sql.NullInt64
		if err := cr.Scan(&c.ID, &c.AreaID, &c.Nome, &c.Descricao, &c.Pratica, &padrao, &c.Meta, &c.RevisaoDias, &tema); err != nil {
			cr.Close()
			return nil, err
		}
		c.Padrao = padrao == 1
		if tema.Valid {
			v := uint64(tema.Int64)
			c.TemaID = &v
		}
		c.Historico = hist[c.ID]
		if c.Historico == nil {
			c.Historico = []Ponto{}
		}
		c.Usada = usos[c.ID]
		if c.Usada == nil {
			c.Usada = []UsoPlugin{}
		}
		if n := len(c.Historico); n > 0 {
			ult := c.Historico[n-1]
			v := ult.Nota
			c.Nota = &v
			c.UltimaData = ult.Data
		}
		c.Lacuna = Lacuna(c.Nota, c.Meta)
		c.Revisao = CalcularRevisao(c.UltimaData, c.RevisaoDias, hoje)
		c.RevStatus, c.RevProxima, c.RevDias = c.Revisao.Status, c.Revisao.Proxima, c.Revisao.Dias
		todas = append(todas, &c)
	}
	if err := cr.Close(); err != nil {
		return nil, err
	}

	res := Resumo{Foco: []uint64{}}
	soma := 0
	for _, c := range todas {
		i, ok := idx[c.AreaID]
		if !ok {
			continue
		}
		a := &areas[i]
		a.Competencias = append(a.Competencias, *c)
		res.Total++
		if c.Nota != nil {
			res.Avaliadas++
			soma += *c.Nota
			a.Avaliadas++
			a.Media += float64(*c.Nota)
		}
		if c.Lacuna > 0 {
			res.AbaixoMeta++
		}
		switch c.RevStatus {
		case "vencida":
			res.Vencidas++
		case "breve":
			res.Breves++
		}
	}
	for i := range areas {
		if areas[i].Avaliadas > 0 {
			areas[i].Media = arred(areas[i].Media / float64(areas[i].Avaliadas))
		}
	}
	if res.Avaliadas > 0 {
		res.Media = arred(float64(soma) / float64(res.Avaliadas))
	}

	// foco: as 5 com maior distância da meta (maior peso total nos plugins desempata)
	cand := []*Competencia{}
	for _, c := range todas {
		if c.Lacuna > 0 {
			cand = append(cand, c)
		}
	}
	peso := func(c *Competencia) int {
		t := 0
		for _, u := range c.Usada {
			t += u.Pct
		}
		return t
	}
	sort.SliceStable(cand, func(i, j int) bool {
		if cand[i].Lacuna != cand[j].Lacuna {
			return cand[i].Lacuna > cand[j].Lacuna
		}
		return peso(cand[i]) > peso(cand[j])
	})
	for i := 0; i < len(cand) && i < 5; i++ {
		res.Foco = append(res.Foco, cand[i].ID)
	}

	return &Visao{Hoje: hoje, Areas: areas, Resumo: res}, nil
}

// -------------------------------------------------
// Potencial dos plugins
// -------------------------------------------------

func (s *Service) Plugins(ctx context.Context) ([]PluginPotencial, error) {
	notas := map[uint64]int{}
	temNota := map[uint64]bool{}
	nr, err := s.db.QueryContext(ctx, `
		SELECT a.competencia_id, a.nota FROM cp_avaliacoes a
		JOIN (SELECT competencia_id, MAX(id) AS id FROM cp_avaliacoes GROUP BY competencia_id) u ON u.id = a.id`)
	if err != nil {
		return nil, err
	}
	for nr.Next() {
		var id uint64
		var n int
		if err := nr.Scan(&id, &n); err != nil {
			nr.Close()
			return nil, err
		}
		notas[id] = n
		temNota[id] = true
	}
	if err := nr.Close(); err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT p.slug, p.nome, p.icone, p.cor, w.competencia_id, c.nome, w.pct
		FROM cp_plugin_pesos w
		JOIN plugins p ON p.slug = w.plugin_slug
		JOIN cp_competencias c ON c.id = w.competencia_id
		ORDER BY p.ordem, p.id, w.pct DESC, w.competencia_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []PluginPotencial{}
	pos := map[string]int{}
	pesos := map[string][]Peso{}
	for rows.Next() {
		var slug, nome, icone, cor, cnome string
		var cid uint64
		var pct int
		if err := rows.Scan(&slug, &nome, &icone, &cor, &cid, &cnome, &pct); err != nil {
			return nil, err
		}
		i, ok := pos[slug]
		if !ok {
			i = len(out)
			pos[slug] = i
			out = append(out, PluginPotencial{Slug: slug, Nome: nome, Icone: icone, Cor: cor, Pesos: []PesoPlugin{}})
		}
		pp := PesoPlugin{CompetenciaID: cid, Nome: cnome, Pct: pct}
		if temNota[cid] {
			v := notas[cid]
			pp.Nota = &v
		}
		pp.Contribuicao = arred(Queda(Peso{cid, pct}, notas[cid]))
		out[i].Pesos = append(out[i].Pesos, pp)
		pesos[slug] = append(pesos[slug], Peso{cid, pct})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Potencial = arred(CalcularPotencial(pesos[out[i].Slug], notas, nil).Atual)
	}
	return out, nil
}

// -------------------------------------------------
// Escrita
// -------------------------------------------------

func (s *Service) existe(ctx context.Context, id uint64) (padrao bool, ok bool, err error) {
	var p int
	err = s.db.QueryRowContext(ctx, `SELECT padrao FROM cp_competencias WHERE id = ?`, id).Scan(&p)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	return p == 1, err == nil, err
}

func (s *Service) Avaliar(ctx context.Context, id uint64, in AvaliarInput) error {
	if in.Nota < 0 || in.Nota > 10 {
		return httpx.Invalido("a nota vai de 0 a 10")
	}
	_, ok, err := s.existe(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("competência")
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO cp_avaliacoes (competencia_id, nota, obs, data) VALUES (?, ?, ?, ?)`,
		id, in.Nota, strings.TrimSpace(in.Obs), s.hoje())
	return err
}

func (s *Service) Atualizar(ctx context.Context, id uint64, in AtualizarInput) error {
	padrao, ok, err := s.existe(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("competência")
	}
	if in.Meta != nil {
		if *in.Meta < 1 || *in.Meta > 10 {
			return httpx.Invalido("a meta vai de 1 a 10")
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE cp_competencias SET meta = ? WHERE id = ?`, *in.Meta, id); err != nil {
			return err
		}
	}
	if in.RevisaoDias != nil {
		if *in.RevisaoDias < 7 || *in.RevisaoDias > 730 {
			return httpx.Invalido("a revisão deve ficar entre 7 e 730 dias")
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE cp_competencias SET revisao_dias = ? WHERE id = ?`, *in.RevisaoDias, id); err != nil {
			return err
		}
	}
	if in.Nome != nil || in.Descricao != nil {
		if padrao {
			return httpx.Conflito("o nome e a descrição das competências padrão não mudam; crie uma sua")
		}
		if in.Nome != nil {
			n := strings.TrimSpace(*in.Nome)
			if n == "" {
				return httpx.Invalido("o nome não pode ficar vazio")
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE cp_competencias SET nome = ? WHERE id = ?`, n, id); err != nil {
				return err
			}
		}
		if in.Descricao != nil {
			if _, err := s.db.ExecContext(ctx, `UPDATE cp_competencias SET descricao = ? WHERE id = ?`, strings.TrimSpace(*in.Descricao), id); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) Criar(ctx context.Context, in CriarInput) (uint64, error) {
	nome := strings.TrimSpace(in.Nome)
	if nome == "" {
		return 0, httpx.Invalido("dê um nome à competência")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM cp_areas WHERE id = ?`, in.AreaID).Scan(&n); err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, httpx.Invalido("área não existe")
	}
	meta := 7
	if in.Meta != nil {
		meta = *in.Meta
	}
	if meta < 1 || meta > 10 {
		return 0, httpx.Invalido("a meta vai de 1 a 10")
	}
	var ordem int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(ordem), 0) + 1 FROM cp_competencias WHERE area_id = ?`, in.AreaID).Scan(&ordem); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO cp_competencias (area_id, nome, descricao, pratica, padrao, meta, ordem) VALUES (?, ?, ?, ?, 0, ?, ?)`,
		in.AreaID, nome, strings.TrimSpace(in.Descricao), strings.TrimSpace(in.Pratica), meta, ordem)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	padrao, ok, err := s.existe(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("competência")
	}
	if padrao {
		return httpx.Conflito("competências padrão não podem ser excluídas")
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM cp_competencias WHERE id = ?`, id)
	return err
}

// Cria (ou devolve) o tema do aparelho de aprendizado para desenvolver a competência.
func (s *Service) Desenvolver(ctx context.Context, id uint64) (temaID uint64, criado bool, err error) {
	var nome, pratica, descricao string
	var tema sql.NullInt64
	err = s.db.QueryRowContext(ctx, `SELECT nome, pratica, descricao, tema_id FROM cp_competencias WHERE id = ?`, id).
		Scan(&nome, &pratica, &descricao, &tema)
	if err == sql.ErrNoRows {
		return 0, false, httpx.NaoEncontrado("competência")
	}
	if err != nil {
		return 0, false, err
	}
	if tema.Valid {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ap_temas WHERE id = ?`, tema.Int64).Scan(&n); err != nil {
			return 0, false, err
		}
		if n > 0 {
			return uint64(tema.Int64), false, nil
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback()

	var total int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ap_temas`).Scan(&total); err != nil {
		return 0, false, err
	}
	obj := strings.TrimSpace(pratica)
	if obj == "" {
		obj = descricao
	}
	if len(obj) > 250 {
		obj = obj[:250]
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO ap_temas (nome, objetivo, motivo, horas_semana, dias_semana, numeracao, cor)
		VALUES (?, ?, ?, 2, 3, 'A', ?)`, "Desenvolver: "+nome, obj, descricao, total%8)
	if err != nil {
		return 0, false, err
	}
	nid, err := res.LastInsertId()
	if err != nil {
		return 0, false, err
	}
	datas := map[string]int{"e": 0, "r": 10, "c": 20}
	for tipo, soma := range datas {
		d := s.agora().AddDate(0, 0, soma).Format(layout)
		if _, err := tx.ExecContext(ctx, `INSERT INTO ap_encontros (tema_id, tipo, data) VALUES (?, ?, ?)`, nid, tipo, d); err != nil {
			return 0, false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE cp_competencias SET tema_id = ? WHERE id = ?`, nid, id); err != nil {
		return 0, false, err
	}
	if err := tx.Commit(); err != nil {
		return 0, false, err
	}
	return uint64(nid), true, nil
}
