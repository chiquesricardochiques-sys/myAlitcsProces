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
	marcas := map[string]string{}
	mr, err := db.QueryContext(ctx, `SELECT compromisso_id, DATE_FORMAT(data, '%Y-%m-%d'), estado FROM ag_marcas WHERE data BETWEEN ? AND ?`, de, ate)
	if err != nil {
		return nil, err
	}
	for mr.Next() {
		var id uint64
		var d, e string
		if err := mr.Scan(&id, &d, &e); err != nil {
			mr.Close()
			return nil, err
		}
		marcas[fmt.Sprintf("%d|%s", id, d)] = e
	}
	mr.Close()

	rows, err := db.QueryContext(ctx, `
		SELECT id, titulo, categoria, local, obrigatorio,
		       COALESCE(DATE_FORMAT(data, '%Y-%m-%d'), ''), COALESCE(dia_semana, 255),
		       COALESCE(DATE_FORMAT(a_partir, '%Y-%m-%d'), ''), COALESCE(DATE_FORMAT(ate, '%Y-%m-%d'), ''),
		       inicio_min, duracao_min
		FROM ag_compromissos
		WHERE (data IS NOT NULL AND data BETWEEN ? AND ?)
		   OR (data IS NULL AND (a_partir IS NULL OR a_partir <= ?) AND (ate IS NULL OR ate >= ?))`, de, ate, ate, de)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			id          uint64
			titulo, cat string
			local       string
			obrig       bool
			data        string
			dow         int
			apartir     string
			fim         string
			ini, dur    int
		)
		if err := rows.Scan(&id, &titulo, &cat, &local, &obrig, &data, &dow, &apartir, &fim, &ini, &dur); err != nil {
			rows.Close()
			return nil, err
		}
		if dow == 255 {
			dow = -1
		}
		for _, d := range Expandir(Regra{Data: data, DiaSemana: dow, APartir: apartir, Ate: fim, InicioMin: ini, DuracaoMin: dur}, de, ate) {
			out = append(out, Item{
				Origem: OrigemAgenda, ID: id, Titulo: titulo, Sub: cat, Data: d,
				InicioMin: ini, DuracaoMin: dur, Obrigatorio: obrig, Repete: dow >= 0,
				Estado: marcas[fmt.Sprintf("%d|%s", id, d)], Local: local,
			})
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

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
		SELECT g.id, t.id, t.nome, g.inicio_min, g.duracao_min,
		       COALESCE(DATE_FORMAT(g.data, '%Y-%m-%d'), ''), COALESCE(g.dia_semana, 255),
		       COALESCE(DATE_FORMAT(g.a_partir, '%Y-%m-%d'), '')
		FROM ap_grade g JOIN ap_temas t ON t.id = g.tema_id
		WHERE (g.data IS NOT NULL AND g.data BETWEEN ? AND ?)
		   OR (g.data IS NULL AND (g.a_partir IS NULL OR g.a_partir <= ?))`, de, ate, ate)
	if err != nil {
		return out, nil
	}
	defer gr.Close()
	for gr.Next() {
		var (
			id, tema uint64
			nome     string
			ini, dur int
			data     string
			dow      int
			apartir  string
		)
		if err := gr.Scan(&id, &tema, &nome, &ini, &dur, &data, &dow, &apartir); err != nil {
			return out, err
		}
		if dow == 255 {
			dow = -1
		}
		for _, d := range Expandir(Regra{Data: data, DiaSemana: dow, APartir: apartir}, de, ate) {
			out = append(out, Item{
				Origem: OrigemEstudo, ID: id, Titulo: nome, Sub: "estudo", Data: d,
				InicioMin: ini, DuracaoMin: dur, Repete: dow >= 0, TemaID: tema,
				Estado: em[fmt.Sprintf("%d|%s", id, d)],
			})
		}
	}
	return out, gr.Err()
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
