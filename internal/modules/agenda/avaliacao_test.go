package agenda

import (
	"testing"

	"gestor-api/internal/horarios"
)

func TestAvaliar(t *testing.T) {
	x := func(tit, data, estado, motivo string) horarios.Item {
		return horarios.Item{Origem: "agenda", Titulo: tit, Data: data, Estado: estado, Motivo: motivo}
	}
	larga := func(data, estado string) horarios.Item {
		i := x("Ler o livro", data, estado, "")
		i.De, i.Ate = "2027-01-04", "2027-01-06"
		return i
	}
	// hoje é quinta, 2027-01-14
	r := avaliar([]horarios.Item{
		x("Academia", "2027-01-05", "feito", ""), x("Academia", "2027-01-07", "pulado", "sem_disposicao"), x("Academia", "2027-01-08", "", ""),
		x("Academia", "2027-01-12", "pulado", ""), x("Academia", "2027-01-14", "", ""), x("Academia", "2027-01-15", "", ""),
		larga("2027-01-04", ""), larga("2027-01-05", "pulado"), larga("2027-01-06", ""),
	}, "2027-01-04", "2027-01-31", "2027-01-14")
	if r.Placar != (Placar{Previstos: 5, Feitos: 1, NaoFeitos: 2, SemRegistro: 2}) {
		t.Errorf("placar = %+v", r.Placar)
	}
	if r.Motivos["sem_disposicao"] != 1 || r.Motivos["nao_disse"] != 2 || len(r.Ocorrencias) != 3 {
		t.Errorf("motivos = %v, ocorrências = %d", r.Motivos, len(r.Ocorrencias))
	}
	if len(r.Semanas) != 2 || r.Semanas[0].Previstos != 4 || r.Semanas[1].NaoFeitos != 1 {
		t.Errorf("semanas = %+v", r.Semanas)
	}
	if r.DiasSemana[1].Previstos != 2 || r.Itens[0].Nome != "Academia" {
		t.Errorf("dias = %+v, itens = %+v", r.DiasSemana, r.Itens)
	}
}
