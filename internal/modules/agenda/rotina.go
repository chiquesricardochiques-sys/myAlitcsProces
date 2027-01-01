package agenda

import (
	"context"
	"database/sql"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

// O aplicativo antigo só sabe "repete toda semana no mesmo dia". Quando ele edita
// algo que é mais do que isso, o que ele não conhece fica como estava.
func manter(in *Entrada, atual *Compromisso) {
	in.PlanoID, in.SemHora = atual.PlanoID, atual.SemHora
	velha := Entrada{Data: atual.Data, Quando: atual.Quando}
	if in.Repete && *atual.Rotina != "" && !velha.semanaSimples() {
		in.Rotina, in.Dias, in.DiaMes, in.Vezes = atual.Rotina, atual.Dias, atual.DiaMes, atual.Vezes
	}
	if !in.Repete && !atual.Repete && atual.Ate > atual.Data { // tarefa de vários dias: mantém o tamanho
		a, _ := horarios.Parse(atual.Data)
		b, _ := horarios.Parse(atual.Ate)
		in.Rotina, in.Ate = atual.Rotina, horarios.SomaDias(in.Data, int(b.Sub(a).Hours()/24))
	}
}

// Toda semana, num dia só e sem limite: é guardado como sempre foi (dia_semana),
// para o aplicativo antigo continuar enxergando.
func (in Entrada) semanaSimples() bool {
	return *in.Rotina == "semana" && len(in.Dias) == 1 && in.Vezes == 0
}

func validaRotina(in *Entrada) error {
	if in.Rotina == nil {
		rot := ""
		if in.Repete {
			rot = "semana"
			t, _ := horarios.Parse(in.Data)
			in.Dias = []string{horarios.NomesDias[t.Weekday()]}
		}
		in.Rotina = &rot
	}
	quer := map[string]bool{}
	for _, d := range in.Dias {
		quer[d] = true
	}
	in.Dias = nil
	for _, n := range horarios.NomesDias {
		if quer[n] {
			in.Dias = append(in.Dias, n)
			delete(quer, n)
		}
	}
	if len(quer) > 0 {
		return httpx.Invalido("dia da semana inválido")
	}
	rot := *in.Rotina
	in.Repete = rot != ""
	if rot != "semana" {
		in.Dias = nil
	}
	if rot != "mes" {
		in.DiaMes = 0
	}
	switch rot {
	case "":
		in.Vezes = 0
		if in.Ate <= in.Data {
			in.Ate = ""
		}
		return nil
	case "dia":
	case "semana":
		if len(in.Dias) == 0 {
			return httpx.Invalido("escolha os dias da semana")
		}
	case "mes":
		if in.DiaMes < 1 || in.DiaMes > 31 {
			return httpx.Invalido("dia do mês vai de 1 a 31")
		}
	default:
		return httpx.Invalido("rotina inválida")
	}
	if in.Vezes < 0 || in.Vezes > 1000 {
		return httpx.Invalido("número de vezes inválido")
	}
	return nil
}

func (in Entrada) regra() *horarios.Regra {
	if *in.Rotina == "" {
		return nil
	}
	r := &horarios.Regra{DiaSemana: -1, Repete: *in.Rotina, APartir: in.Data, Ate: in.Ate, DiaMes: in.DiaMes, Vezes: in.Vezes}
	for i, n := range horarios.NomesDias {
		for _, d := range in.Dias {
			r.Dias[i] = r.Dias[i] || d == n
		}
	}
	return r
}

// Confere o plano e leva o começo da rotina para o primeiro dia em que ela acontece.
func (s *Service) dentroDoPlano(ctx context.Context, in *Entrada) error {
	r, fim := in.regra(), ""
	if in.PlanoID > 0 {
		var ini string
		err := s.db.QueryRowContext(ctx, `
			SELECT DATE_FORMAT(inicio, '%Y-%m-%d'), COALESCE(DATE_FORMAT(fim, '%Y-%m-%d'), '') FROM ag_planos WHERE id = ?`, in.PlanoID).Scan(&ini, &fim)
		if err == sql.ErrNoRows {
			return httpx.NaoEncontrado("plano")
		}
		if err != nil {
			return horarios.ErroBanco(err)
		}
		if in.Data < ini || (fim != "" && in.Data > fim) {
			return httpx.Invalido("a data fica fora do período do plano")
		}
		if r == nil && fim != "" && in.Ate > fim {
			return httpx.Invalido("a tarefa passa do fim do plano")
		}
	}
	if r == nil {
		return nil
	}
	if fim != "" && (r.Ate == "" || fim < r.Ate) {
		r.Ate = fim
	}
	l := horarios.Expandir(*r, in.Data, horarios.SomaDias(in.Data, 31))
	if len(l) == 0 {
		return httpx.Invalido("nesse período a rotina não acontece nenhuma vez")
	}
	in.Data = l[0]
	return nil
}
