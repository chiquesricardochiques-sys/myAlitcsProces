package registros

import "testing"

func tipoConta() *Tipo {
	return &Tipo{
		Slug: "conta", StatusLista: []string{"aberta", "paga"}, StatusPadrao: "aberta",
		Campos: []Campo{
			{Chave: "descricao", Rotulo: "Conta", Tipo: "texto", Obrigatorio: true, Destino: "dados"},
			{Chave: "natureza", Rotulo: "Natureza", Tipo: "selecao", Opcoes: []string{"pagar", "receber"}, Destino: "dados"},
			{Chave: "valor", Rotulo: "Valor", Tipo: "dinheiro", Destino: "valor"},
			{Chave: "vence", Rotulo: "Vencimento", Tipo: "data", Destino: "data"},
		},
	}
}

func TestAplicarCamposDistribuiPorDestino(t *testing.T) {
	x := &Registro{dados: map[string]any{}}
	err := aplicarCampos(tipoConta(), x, map[string]any{
		"descricao": " Aluguel ", "natureza": "pagar", "valor": "1.500,5x", "vence": "2026-12-30",
	}, true)
	if err == nil {
		t.Fatal("valor inválido deveria dar erro")
	}

	x = &Registro{dados: map[string]any{}}
	err = aplicarCampos(tipoConta(), x, map[string]any{
		"descricao": " Aluguel ", "natureza": "pagar", "valor": 1500.555, "vence": "2026-12-30",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if x.Valor == nil || *x.Valor != 1500.56 {
		t.Fatalf("valor = %v", x.Valor)
	}
	if x.DataRef == nil || *x.DataRef != "2026-12-30" {
		t.Fatalf("data = %v", x.DataRef)
	}
	if x.dados["descricao"] != "Aluguel" || x.dados["natureza"] != "pagar" {
		t.Fatalf("dados = %v", x.dados)
	}
}

func TestObrigatorioSelecaoEData(t *testing.T) {
	if err := aplicarCampos(tipoConta(), &Registro{dados: map[string]any{}}, map[string]any{}, true); err == nil {
		t.Fatal("faltou campo obrigatório")
	}
	if err := aplicarCampos(tipoConta(), &Registro{dados: map[string]any{}}, map[string]any{"descricao": "x", "natureza": "outra"}, true); err == nil {
		t.Fatal("opção inválida deveria falhar")
	}
	if err := aplicarCampos(tipoConta(), &Registro{dados: map[string]any{}}, map[string]any{"descricao": "x", "vence": "30/12/2026"}, true); err == nil {
		t.Fatal("data inválida deveria falhar")
	}
}

func TestAtualizacaoParcialELimparCampo(t *testing.T) {
	v := 10.0
	x := &Registro{Valor: &v, dados: map[string]any{"descricao": "A", "natureza": "pagar"}}
	if err := aplicarCampos(tipoConta(), x, map[string]any{"natureza": nil}, false); err != nil {
		t.Fatal(err)
	}
	if _, ok := x.dados["natureza"]; ok {
		t.Fatal("natureza deveria ter sido apagada")
	}
	if x.dados["descricao"] != "A" || x.Valor == nil {
		t.Fatal("o que não foi enviado deve ficar como está")
	}
	if err := aplicarCampos(tipoConta(), x, map[string]any{"descricao": nil}, false); err == nil {
		t.Fatal("não pode esvaziar campo obrigatório")
	}
}

func TestCondicaoDoEvento(t *testing.T) {
	v := 5.0
	com := &Registro{Valor: &v, Campos: map[string]any{"natureza": "pagar"}}
	sem := &Registro{Campos: map[string]any{}}

	if !condicaoOk(EventoDef{ExigeCampo: "valor"}, com) || condicaoOk(EventoDef{ExigeCampo: "valor"}, sem) {
		t.Fatal("exige valor")
	}
	if !condicaoOk(EventoDef{ExigeCampo: "natureza", ExigeValor: "pagar"}, com) {
		t.Fatal("exige natureza=pagar")
	}
	if condicaoOk(EventoDef{ExigeCampo: "natureza", ExigeValor: "receber"}, com) {
		t.Fatal("natureza diferente não pode disparar")
	}
	if !condicaoOk(EventoDef{}, sem) {
		t.Fatal("sem condição sempre dispara")
	}
}

func TestPermiteStatus(t *testing.T) {
	tp := tipoConta()
	if !tp.permiteStatus("paga") || !tp.permiteStatus("sugerido") || !tp.permiteStatus("previsto") || tp.permiteStatus("xis") {
		t.Fatal("status permitidos")
	}
}
