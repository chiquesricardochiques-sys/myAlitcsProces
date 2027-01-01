package horarios

import (
	"context"
	"database/sql"
	"strings"

	"gestor-api/internal/httpx"
)

// Dias da semana como o banco guarda (SET), na ordem do time.Weekday.
var NomesDias = [7]string{"dom", "seg", "ter", "qua", "qui", "sex", "sab"}

// Uma linha de ag_compromissos pronta para espalhar: o que é e quando acontece.
// A regra já vem cortada no período do plano.
type Registro struct {
	Item
	Regra  Regra
	Parado bool // o plano está pausado ou concluído
	Cru    Cru
}

// O que a pessoa escreveu, antes de cortar no período do plano.
type Cru struct {
	Data, Ate string
	Inicio    int
	SemHora   bool
}

func (r Registro) VariosDias() bool { return !r.Repete && r.Regra.Ate > r.Regra.Data }

// O nome da rotina e os dias, no formato da API.
func (r Registro) Rotina() (string, []string) {
	dias, rot := []string{}, r.Regra.Repete
	if rot == "" && r.Regra.DiaSemana >= 0 {
		return "semana", []string{NomesDias[r.Regra.DiaSemana]}
	}
	for i, n := range NomesDias {
		if r.Regra.Dias[i] {
			dias = append(dias, n)
		}
	}
	return rot, dias
}

// filtro usa c (ag_compromissos) e p (ag_planos).
func Registros(ctx context.Context, db *sql.DB, filtro string, args ...any) ([]Registro, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT c.id, c.titulo, c.categoria, c.local, COALESCE(c.obs, ''), c.obrigatorio,
		       COALESCE(DATE_FORMAT(c.data, '%Y-%m-%d'), ''), COALESCE(c.dia_semana, 255),
		       COALESCE(DATE_FORMAT(c.a_partir, '%Y-%m-%d'), ''), COALESCE(DATE_FORMAT(c.ate, '%Y-%m-%d'), ''),
		       c.inicio_min, c.duracao_min, c.sem_hora,
		       COALESCE(c.repete, ''), COALESCE(c.dias_semana, ''), COALESCE(c.dia_mes, 0), COALESCE(c.vezes, 0),
		       COALESCE(p.id, 0), COALESCE(p.titulo, ''), COALESCE(p.status, 'ativo'),
		       COALESCE(DATE_FORMAT(p.inicio, '%Y-%m-%d'), ''), COALESCE(DATE_FORMAT(p.fim, '%Y-%m-%d'), '')
		FROM ag_compromissos c LEFT JOIN ag_planos p ON p.id = c.plano_id
		WHERE `+filtro+` ORDER BY c.id`, args...)
	if err != nil {
		return nil, ErroBanco(err)
	}
	defer rows.Close()
	var out []Registro
	limitados := false
	for rows.Next() {
		var r Registro
		var dow int
		var semHora bool
		var dias, status, pini, pfim string
		g := &r.Regra
		if err := rows.Scan(&r.ID, &r.Titulo, &r.Sub, &r.Local, &r.Obs, &r.Obrigatorio, &g.Data, &dow, &g.APartir, &g.Ate,
			&r.InicioMin, &r.DuracaoMin, &semHora, &g.Repete, &dias, &g.DiaMes, &g.Vezes,
			&r.PlanoID, &r.Plano, &status, &pini, &pfim); err != nil {
			return nil, err
		}
		if dow == 255 {
			dow = -1
		}
		g.DiaSemana = dow
		for i, n := range NomesDias {
			g.Dias[i] = strings.Contains(dias, n)
		}
		r.Origem, r.Parado, r.Vezes = OrigemAgenda, status != "ativo", g.Vezes
		r.Repete = g.Repete != "" || dow >= 0
		r.Cru = Cru{Data: g.Data, Ate: g.Ate, Inicio: r.InicioMin, SemHora: semHora}
		if r.Repete {
			r.Cru.Data = g.APartir
		}
		if r.VariosDias() {
			r.Item.De, r.Item.Ate = g.Data, g.Ate
			limitados = true
		}
		if semHora {
			r.InicioMin = -1
		}
		if r.Repete {
			if pini > g.APartir {
				g.APartir = pini
			}
			if pfim != "" && (g.Ate == "" || pfim < g.Ate) {
				g.Ate = pfim
			}
		}
		limitados = limitados || g.Vezes > 0
		out = append(out, r)
	}
	if err := rows.Err(); err != nil || !limitados {
		return out, err
	}
	pulos, feito := map[uint64]map[string]bool{}, map[uint64]string{}
	mr, err := db.QueryContext(ctx, `
		SELECT m.compromisso_id, DATE_FORMAT(m.data, '%Y-%m-%d'), m.estado
		FROM ag_marcas m JOIN ag_compromissos c ON c.id = m.compromisso_id
		WHERE c.vezes IS NOT NULL OR c.ate > c.data ORDER BY m.data DESC`)
	if err != nil {
		return nil, err
	}
	defer mr.Close()
	for mr.Next() {
		var id uint64
		var d, e string
		if err := mr.Scan(&id, &d, &e); err != nil {
			return nil, err
		}
		if e == "feito" {
			feito[id] = d // fica o primeiro dia
			continue
		}
		if pulos[id] == nil {
			pulos[id] = map[string]bool{}
		}
		pulos[id][d] = true
	}
	for i := range out {
		out[i].Regra.Pulados = pulos[out[i].ID]
		if out[i].VariosDias() {
			out[i].Regra.FeitoEm = feito[out[i].ID]
		}
	}
	return out, mr.Err()
}

// Tabela ou coluna que não existe: quase sempre é o SQL novo que ainda não rodou.
func ErroBanco(err error) error {
	if err != nil && (strings.Contains(err.Error(), "Error 1054") || strings.Contains(err.Error(), "Error 1146")) {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o SQL novo da agenda no banco (1-agenda.sql e 2-ocorrencias.sql)"}
	}
	return err
}
