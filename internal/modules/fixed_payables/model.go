package fixedpayables

import "time"

// ocorrenciasAno diz quantas vezes por ano cada periodicidade acontece.
var ocorrenciasAno = map[string]float64{
	"mensal":     12,
	"bimestral":  6,
	"trimestral": 4,
	"semestral":  2,
	"anual":      1,
}

// PagamentoFixo — Pagamentos fixos: regras de pagamentos recorrentes (hospedagem, serviços, contratos).
type PagamentoFixo struct {
	ID                     int64     `json:"id"`
	Descricao              string    `json:"descricao"`
	Beneficiario           string    `json:"beneficiario"`
	Valor                  float64   `json:"valor"`
	Periodicidade          string    `json:"periodicidade"`
	DiaVencimento          int       `json:"dia_vencimento"`
	DataInicio             *string   `json:"data_inicio"`
	DataFim                *string   `json:"data_fim"`
	FormaPagamento         string    `json:"forma_pagamento"`
	Status                 string    `json:"status"`
	Observacoes            string    `json:"observacoes"`
	ValorMensalEquivalente float64   `json:"valor_mensal_equivalente"`
	CriadoEm               time.Time `json:"criado_em"`
	AtualizadoEm           time.Time `json:"atualizado_em"`
}

// PagamentoFixoInput são os dados recebidos no insert e no update.
type PagamentoFixoInput struct {
	Descricao      string  `json:"descricao"`
	Beneficiario   string  `json:"beneficiario"`
	Valor          float64 `json:"valor"`
	Periodicidade  string  `json:"periodicidade"`
	DiaVencimento  int     `json:"dia_vencimento"`
	DataInicio     *string `json:"data_inicio"`
	DataFim        *string `json:"data_fim"`
	FormaPagamento string  `json:"forma_pagamento"`
	Status         string  `json:"status"`
	Observacoes    string  `json:"observacoes"`
}
