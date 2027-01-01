package horarios

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"gestor-api/internal/httpx"
)

// Carrega tudo o que acontece em [de, ate]: compromissos da agenda e horários
// da grade de estudo, já espalhados dia a dia, com o feito/pulado de cada dia.
func Carregar(ctx context.Context, db *sql.DB, de, ate string) ([]Item, error) {
	var out []Item

	// ---------- agenda ----------
	marcas := map[string][3]string{}
	mr, err := db.QueryContext(ctx, `SELECT compromisso_id, DATE_FORMAT(data, '%Y-%m-%d'), estado, COALESCE(motivo, ''), nota FROM ag_marcas WHERE data BETWEEN ? AND ?`, de, ate)
	if err != nil {
		return nil, ErroBanco(err)
	}
	for mr.Next() {
		var id uint64
		var d string
		var e [3]string
		if err := mr.Scan(&id, &d, &e[0], &e[1], &e[2]); err != nil {
			mr.Close()
			return nil, err
		}
		marcas[fmt.Sprintf("%d|%s", id, d)] = e
	}
	mr.Close()

	regs, err := Registros(ctx, db, `(c.data <= ? AND COALESCE(c.ate, c.data) >= ?)
		OR (c.data IS NULL AND (c.a_partir IS NULL OR c.a_partir <= ?) AND (c.ate IS NULL OR c.ate >= ?))`, ate, de, ate, de)
	if err != nil {
		return nil, err
	}
	hoje := Hoje()
	for _, r := range regs {
		for _, o := range Ocorrencias(r.Regra, de, ate) {
			if r.Parado && o.Data >= hoje {
				continue // plano pausado ou concluído: fica só o que já passou
			}
			it := r.Item
			m := marcas[fmt.Sprintf("%d|%s", r.ID, o.Data)]
			it.Data, it.Vez, it.Estado, it.Motivo, it.Nota = o.Data, o.Vez, m[0], m[1], m[2]
			out = append(out, it)
		}
	}

	out = append(out, revisoes(ctx, db, de, ate)...)

	// ---------- grade de estudo (pode não existir se o 04 não foi rodado) ----------
	em := map[string]string{}
	gm, err := db.QueryContext(ctx, `SELECT grade_id, DATE_FORMAT(data, '%Y-%m-%d'), tipo FROM ap_grade_marcas WHERE data BETWEEN ? AND ?`, de, ate)
	if err != nil {
		return out, nil
	}
	for gm.Next() {
		var id uint64
		var d, tp string
		if gm.Scan(&id, &d, &tp) == nil {
			if tp == "pulado" || em[fmt.Sprintf("%d|%s", id, d)] == "" {
				em[fmt.Sprintf("%d|%s", id, d)] = tp
			}
		}
	}
	gm.Close()

	gr, err := db.QueryContext(ctx, `
		SELECT g.id, t.id, t.nome, COALESCE(p.id, 0), COALESCE(p.titulo, ''), g.inicio_min, g.duracao_min,
		       COALESCE(DATE_FORMAT(g.data, '%Y-%m-%d'), ''), COALESCE(g.dia_semana, 255),
		       COALESCE(DATE_FORMAT(g.a_partir, '%Y-%m-%d'), '')
		FROM ap_grade g JOIN ap_temas t ON t.id = g.tema_id
		LEFT JOIN ag_planos p ON p.tema_id = t.id
		WHERE (g.data IS NOT NULL AND g.data BETWEEN ? AND ?)
		   OR (g.data IS NULL AND (g.a_partir IS NULL OR g.a_partir <= ?))`, de, ate, ate)
	if err != nil {
		return out, nil
	}
	defer gr.Close()
	for gr.Next() {
		var (
			id, tema, pid uint64
			nome, plano   string
			ini, dur      int
			data          string
			dow           int
			apartir       string
		)
		if err := gr.Scan(&id, &tema, &nome, &pid, &plano, &ini, &dur, &data, &dow, &apartir); err != nil {
			return out, err
		}
		if dow == 255 {
			dow = -1
		}
		for _, d := range Expandir(Regra{Data: data, DiaSemana: dow, APartir: apartir}, de, ate) {
			out = append(out, Item{
				Origem: OrigemEstudo, ID: id, Titulo: nome, Sub: "estudo", Data: d,
				InicioMin: ini, DuracaoMin: dur, Repete: dow >= 0, TemaID: tema, PlanoID: pid, Plano: plano,
				Estado: em[fmt.Sprintf("%d|%s", id, d)],
			})
		}
	}
	return out, gr.Err()
}

// O meio dia de revisão dos plugins ocupa a agenda como um prazo de projeto, que
// todos os aplicativos já conhecem. Sem a tabela (6-revisoes.sql), não aparece.
func revisoes(ctx context.Context, db *sql.DB, de, ate string) []Item {
	rows, err := db.QueryContext(ctx, `SELECT id, titulo, DATE_FORMAT(data, '%Y-%m-%d'), inicio_min, duracao_min, feita_em IS NOT NULL
		FROM rp_revisoes WHERE data BETWEEN ? AND ?`, de, ate)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		it := Item{Origem: OrigemProjetos, Sub: "Revisão dos plugins"}
		var feita bool
		if rows.Scan(&it.RevisaoID, &it.Titulo, &it.Data, &it.InicioMin, &it.DuracaoMin, &feita) != nil {
			continue
		}
		if !strings.HasPrefix(it.Titulo, "Revisão") {
			it.Titulo = "Revisão: " + it.Titulo // na agenda, só "Negócio" não diria o que é
		}
		it.ID = 1_000_000_000 + it.RevisaoID // longe dos números da agenda: quem não conhece a revisão não abre um compromisso por engano
		if feita {
			it.Estado = "feito"
		}
		out = append(out, it)
	}
	return out
}

// Choques de um horário que a pessoa quer marcar.
func Buscar(ctx context.Context, db *sql.DB, c Candidato) ([]Item, error) {
	datas := c.Datas()
	if len(datas) == 0 {
		return nil, nil
	}
	de, ate := datas[0], datas[len(datas)-1]
	itens, err := Carregar(ctx, db, de, ate)
	if err != nil {
		return nil, err
	}
	return Conflitos(itens, c), nil
}

// Texto para a pessoa: "Dentista (14:00–15:00)".
func (i Item) Resumo() string {
	return fmt.Sprintf("%s (%s–%s)", i.Titulo, Hora(i.InicioMin), Hora((i.InicioMin+i.DuracaoMin)%(24*60)))
}

// Erro 409 com a lista do que já ocupa o horário. Quem chama pode tentar de
// novo com forcar=true se a pessoa decidir marcar mesmo assim.
func ErroConflito(l []Item) error {
	nomes := make([]string, 0, len(l))
	for _, i := range l {
		nomes = append(nomes, i.Resumo())
	}
	return &httpx.Erro{Status: 409, Msg: "Já tem algo nesse horário: " + strings.Join(nomes, ", "), Conflitos: l}
}
