package agenda

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

// ---------- contagem ----------

// Quantos dias deste registro já foram feitos, já passaram e existem ao todo.
func contar(r horarios.Registro, marcas map[string]DiaMarca, hoje string, diaADia bool) Registro {
	rot, dias := r.Rotina()
	x := Registro{Compromisso: Compromisso{
		ID: r.ID, Titulo: r.Titulo, Categoria: r.Sub, Local: r.Local, Obs: r.Obs, Obrigatorio: r.Obrigatorio,
		Data: r.Cru.Data, Ate: r.Cru.Ate, Repete: r.Repete, InicioMin: r.Cru.Inicio, DuracaoMin: r.DuracaoMin,
		Quando: Quando{PlanoID: r.PlanoID, Rotina: &rot, Dias: dias, DiaMes: r.Regra.DiaMes, Vezes: r.Regra.Vezes, SemHora: r.Cru.SemHora},
	}}
	for _, m := range marcas {
		if m.Estado == "feito" {
			x.Feitos++
		} else {
			x.NaoFeitos++
		}
	}
	g := r.Regra
	fim, temFim := g.Ate, g.Ate != "" || g.Vezes > 0 || !r.Repete
	if fim == "" {
		fim = horarios.SomaDias(hoje, 31)
		if temFim {
			fim = "2200-12-31" // quem limita é o número de vezes ou a data única
		}
	}
	ini := g.APartir
	if !r.Repete {
		ini, fim = g.Data, max(g.Data, g.Ate)
	}
	total := 0
	for _, d := range horarios.Expandir(g, ini, fim) {
		m := marcas[d]
		if diaADia {
			x.DiaADia = append(x.DiaADia, DiaMarca{Data: d, Estado: m.Estado, Motivo: m.Motivo, Nota: m.Nota})
		}
		if m.Estado == "pulado" {
			continue
		}
		total++
		x.Ultima = d
		if d <= hoje {
			x.AteHoje++
		}
		if x.Proxima == "" && d >= hoje && m.Estado == "" && !r.Parado {
			x.Proxima = d
		}
	}
	if r.VariosDias() { // é uma coisa só, mesmo ocupando vários dias
		total, x.AteHoje, x.Ultima = 1, 0, g.Ate
		if g.Ate <= hoje || x.Feitos > 0 {
			x.AteHoje = 1
		}
		x.Feitos = min(x.Feitos, 1)
	}
	if temFim {
		x.Total = &total
	} else {
		x.Ultima = ""
	}
	return x
}

func (s *Service) andamento(ctx context.Context, diaADia bool, filtro string, args ...any) ([]Registro, error) {
	regs, err := horarios.Registros(ctx, s.db, filtro, args...)
	if err != nil {
		return nil, err
	}
	marcas := map[uint64]map[string]DiaMarca{}
	rows, err := s.db.QueryContext(ctx, `SELECT compromisso_id, DATE_FORMAT(data, '%Y-%m-%d'), estado, COALESCE(motivo, ''), nota FROM ag_marcas`)
	if err != nil {
		return nil, horarios.ErroBanco(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var m DiaMarca
		if err := rows.Scan(&id, &m.Data, &m.Estado, &m.Motivo, &m.Nota); err != nil {
			return nil, err
		}
		if marcas[id] == nil {
			marcas[id] = map[string]DiaMarca{}
		}
		marcas[id][m.Data] = m
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []Registro{}
	for _, r := range regs {
		out = append(out, contar(r, marcas[r.ID], s.hoje(), diaADia))
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Proxima == "") != (b.Proxima == "") {
			return b.Proxima == ""
		}
		return a.Proxima < b.Proxima
	})
	return out, nil
}

// As rotinas soltas: o que se repete e não faz parte de nenhum plano.
func (s *Service) Rotinas(ctx context.Context) ([]Registro, error) {
	return s.andamento(ctx, false, `c.plano_id IS NULL AND c.data IS NULL`)
}

// O que acontece uma vez e não faz parte de nenhum plano, para a linha do tempo.
func (s *Service) Soltas(ctx context.Context, de, ate string) ([]Registro, error) {
	a, ok1 := horarios.Parse(de)
	b, ok2 := horarios.Parse(ate)
	if !ok1 || !ok2 || b.Before(a) {
		return nil, httpx.Invalido("período inválido")
	}
	return s.andamento(ctx, true, `c.plano_id IS NULL AND c.data <= ? AND COALESCE(c.ate, c.data) >= ?`, ate, de)
}

// ---------- planos ----------

func (s *Service) planos(ctx context.Context, filtro string, args ...any) ([]Plano, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.titulo, p.objetivo, p.categoria, DATE_FORMAT(p.inicio, '%Y-%m-%d'), COALESCE(DATE_FORMAT(p.fim, '%Y-%m-%d'), ''),
		       p.status, COALESCE(p.tema_id, 0), COALESCE(p.projeto_id, 0), COALESCE(t.nome, ''), COALESCE(j.nome, '')
		FROM ag_planos p LEFT JOIN ap_temas t ON t.id = p.tema_id LEFT JOIN projetos j ON j.id = p.projeto_id
		WHERE `+filtro+` ORDER BY p.status, p.inicio, p.id`, args...)
	if err != nil {
		return nil, horarios.ErroBanco(err)
	}
	defer rows.Close()
	out := []Plano{}
	for rows.Next() {
		var p Plano
		if err := rows.Scan(&p.ID, &p.Titulo, &p.Objetivo, &p.Categoria, &p.Inicio, &p.Fim, &p.Status, &p.TemaID, &p.ProjetoID,
			&p.TemaNome, &p.ProjetoNome); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (p *Plano) somar(l []Registro) {
	if p.Lista = l; l == nil {
		p.Lista = []Registro{}
	}
	total, vistos := 0, map[string]bool{}
	p.Total, p.Categorias = &total, []string{}
	for _, r := range l {
		p.Registros++
		p.Feitos += r.Feitos
		p.NaoFeitos += r.NaoFeitos
		p.AteHoje += r.AteHoje
		if r.Total == nil {
			p.Total = nil
		} else {
			total += *r.Total
		}
		if !vistos[r.Categoria] {
			vistos[r.Categoria] = true
			p.Categorias = append(p.Categorias, r.Categoria)
		}
	}
}

func (s *Service) Planos(ctx context.Context) ([]Plano, error) {
	out, err := s.planos(ctx, `1 = 1`)
	if err != nil {
		return nil, err
	}
	l, err := s.andamento(ctx, false, `c.plano_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	por := map[uint64][]Registro{}
	for _, r := range l {
		por[r.PlanoID] = append(por[r.PlanoID], r)
	}
	for i := range out {
		out[i].somar(por[out[i].ID])
	}
	return out, nil
}

func (s *Service) ObterPlano(ctx context.Context, id uint64) (*PlanoCompleto, error) {
	l, err := s.planos(ctx, `p.id = ?`, id)
	if err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, httpx.NaoEncontrado("plano")
	}
	p := &PlanoCompleto{Plano: l[0], Proximos: []horarios.Item{}}
	regs, err := s.andamento(ctx, true, `c.plano_id = ?`, id)
	if err != nil {
		return nil, err
	}
	p.somar(regs)
	sem, err := s.Semana(ctx, s.hoje(), horarios.SomaDias(s.hoje(), 13))
	if err != nil {
		return nil, err
	}
	for _, d := range sem.Dias {
		for _, it := range d.Itens {
			if it.PlanoID == id {
				p.Proximos = append(p.Proximos, it)
			}
		}
	}
	return p, nil
}

func (s *Service) validaPlano(ctx context.Context, in *PlanoEntrada, id uint64) error {
	in.Titulo, in.Objetivo = strings.TrimSpace(in.Titulo), strings.TrimSpace(in.Objetivo)
	if in.Titulo == "" || len([]rune(in.Titulo)) > 160 || len([]rune(in.Objetivo)) > 255 {
		return httpx.Invalido("informe o título (até 160 letras) e uma descrição de até 255")
	}
	if in.Categoria == "" {
		in.Categoria = "outro"
	}
	if in.Status == "" {
		in.Status = "ativo"
	}
	if !Categorias[in.Categoria] {
		return httpx.Invalido("categoria inválida")
	}
	if in.Status != "ativo" && in.Status != "pausado" && in.Status != "concluido" {
		return httpx.Invalido("status deve ser ativo, pausado ou concluido")
	}
	if _, ok := horarios.Parse(in.Inicio); !ok {
		return httpx.Invalido("data de início inválida (use AAAA-MM-DD)")
	}
	if in.Fim != "" {
		if _, ok := horarios.Parse(in.Fim); !ok {
			return httpx.Invalido("data final inválida")
		}
		if in.Fim < in.Inicio {
			return httpx.Invalido("a data final vem antes do início")
		}
	}
	for _, x := range []struct {
		id              uint64
		tabela, col, oq string
	}{{in.TemaID, "ap_temas", "tema_id", "estudo"}, {in.ProjetoID, "projetos", "projeto_id", "projeto"}} {
		if x.id == 0 {
			continue
		}
		var existe, usado int
		err := s.db.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM `+x.tabela+` WHERE id = ?), (SELECT COUNT(*) FROM ag_planos WHERE `+x.col+` = ? AND id <> ?)`,
			x.id, x.id, id).Scan(&existe, &usado)
		if err != nil {
			return horarios.ErroBanco(err)
		}
		if existe == 0 {
			return httpx.NaoEncontrado(x.oq)
		}
		if usado > 0 {
			return httpx.Conflito("esse " + x.oq + " já está ligado a outro plano")
		}
	}
	return nil
}

const colunasPlano = ` SET titulo = ?, objetivo = ?, categoria = ?, inicio = ?, fim = NULLIF(?, ''), status = ?, tema_id = NULLIF(?, 0), projeto_id = NULLIF(?, 0)`

func (in PlanoEntrada) valores() []any {
	return []any{in.Titulo, in.Objetivo, in.Categoria, in.Inicio, in.Fim, in.Status, in.TemaID, in.ProjetoID}
}

func (s *Service) CriarPlano(ctx context.Context, in PlanoEntrada) (uint64, error) {
	if err := s.validaPlano(ctx, &in, 0); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO ag_planos`+colunasPlano, in.valores()...)
	if err != nil {
		return 0, horarios.ErroBanco(err)
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (s *Service) AtualizarPlano(ctx context.Context, id uint64, in PlanoEntrada) error {
	l, err := s.planos(ctx, `p.id = ?`, id)
	if err != nil {
		return err
	}
	if len(l) == 0 {
		return httpx.NaoEncontrado("plano")
	}
	if err := s.validaPlano(ctx, &in, id); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE ag_planos`+colunasPlano+` WHERE id = ?`, append(in.valores(), id)...)
	return err
}

// Leva o plano para frente ou para trás, com tudo o que está dentro. O que já
// foi marcado (feito ou não) fica no dia em que aconteceu.
func (s *Service) MoverPlano(ctx context.Context, id uint64, dias int) error {
	if dias == 0 || dias < -3660 || dias > 3660 {
		return httpx.Invalido("número de dias inválido")
	}
	l, err := s.planos(ctx, `p.id = ?`, id)
	if err != nil {
		return err
	}
	if len(l) == 0 {
		return httpx.NaoEncontrado("plano")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE ag_planos SET inicio = inicio + INTERVAL ? DAY, fim = fim + INTERVAL ? DAY WHERE id = ?`, dias, dias, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE ag_compromissos SET data = data + INTERVAL ? DAY, a_partir = a_partir + INTERVAL ? DAY, ate = ate + INTERVAL ? DAY
		WHERE plano_id = ? AND id NOT IN (SELECT compromisso_id FROM ag_marcas)`, dias, dias, dias, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Apaga o plano e tudo o que está dentro. Para só encerrar, use status concluido.
func (s *Service) ExcluirPlano(ctx context.Context, id uint64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM ag_planos WHERE id = ?`, id)
	if err != nil {
		return horarios.ErroBanco(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado("plano")
	}
	return nil
}

// ---------- rotas ----------

func responder(c *gin.Context, status int, v any, err error) {
	if err != nil {
		httpx.Responder(c, err)
		return
	}
	if v == nil {
		c.Status(status)
		return
	}
	c.JSON(status, v)
}

func (h *Controller) rotinas(c *gin.Context) {
	r, err := h.svc.Rotinas(c.Request.Context())
	responder(c, http.StatusOK, r, err)
}

func (h *Controller) soltas(c *gin.Context) {
	r, err := h.svc.Soltas(c.Request.Context(), c.Query("de"), c.Query("ate"))
	responder(c, http.StatusOK, r, err)
}

func (h *Controller) avaliacao(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("plano_id"), 10, 64)
	r, err := h.svc.Avaliar(c.Request.Context(), c.Query("de"), c.Query("ate"), id)
	responder(c, http.StatusOK, r, err)
}

func (h *Controller) moverPlano(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	var in struct {
		Dias int `json:"dias"`
	}
	if ok && httpx.Corpo(c, &in) {
		responder(c, http.StatusOK, gin.H{"id": id}, h.svc.MoverPlano(c.Request.Context(), id, in.Dias))
	}
}

func (h *Controller) planos(c *gin.Context) {
	r, err := h.svc.Planos(c.Request.Context())
	responder(c, http.StatusOK, r, err)
}

func (h *Controller) obterPlano(c *gin.Context) {
	if id, ok := httpx.ID(c, "id"); ok {
		r, err := h.svc.ObterPlano(c.Request.Context(), id)
		responder(c, http.StatusOK, r, err)
	}
}

func (h *Controller) criarPlano(c *gin.Context) {
	var in PlanoEntrada
	if httpx.Corpo(c, &in) {
		id, err := h.svc.CriarPlano(c.Request.Context(), in)
		responder(c, http.StatusCreated, gin.H{"id": id}, err)
	}
}

func (h *Controller) atualizarPlano(c *gin.Context) {
	id, ok := httpx.ID(c, "id")
	var in PlanoEntrada
	if ok && httpx.Corpo(c, &in) {
		responder(c, http.StatusOK, gin.H{"id": id}, h.svc.AtualizarPlano(c.Request.Context(), id, in))
	}
}

func (h *Controller) excluirPlano(c *gin.Context) {
	if id, ok := httpx.ID(c, "id"); ok {
		responder(c, http.StatusNoContent, nil, h.svc.ExcluirPlano(c.Request.Context(), id))
	}
}
