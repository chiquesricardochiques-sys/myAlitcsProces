package fixedexpenses

import "time"

// ocorrenciasAno diz quantas vezes por ano cada periodicidade acontece.
var ocorrenciasAno = map[string]float64{
	"mensal":     12,
	"bimestral":  6,
	"trimestral": 4,
	"semestral":  2,
	"anual":      1,
}

// DespesaFixa — Despesas fixas: custos recorrentes com periodicidade, valor e categoria.
type DespesaFixa struct {
	ID                     int64     `json:"id"`
	Descricao              string    `json:"descricao"`
	Categoria              string    `json:"categoria"`
	Valor                  float64   `json:"valor"`
	Periodicidade          string    `json:"periodicidade"`
	DiaVencimento          int       `json:"dia_vencimento"`
	DataInicio             *string   `json:"data_inicio"`
	DataFim                *string   `json:"data_fim"`
	Status                 string    `json:"status"`
	Observacoes            string    `json:"observacoes"`
	ValorMensalEquivalente float64   `json:"valor_mensal_equivalente"`
	CriadoEm               time.Time `json:"criado_em"`
	AtualizadoEm           time.Time `json:"atualizado_em"`
}

// DespesaFixaInput são os dados recebidos no insert e no update.
type DespesaFixaInput struct {
	Descricao     string  `json:"descricao"`
	Categoria     string  `json:"categoria"`
	Valor         float64 `json:"valor"`
	Periodicidade string  `json:"periodicidade"`
	DiaVencimento int     `json:"dia_vencimento"`
	DataInicio    *string `json:"data_inicio"`
	DataFim       *string `json:"data_fim"`
	Status        string  `json:"status"`
	Observacoes   string  `json:"observacoes"`
}
