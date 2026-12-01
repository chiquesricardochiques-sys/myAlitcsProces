package subscriptions

import "time"

// ocorrenciasAno diz quantas vezes por ano cada periodicidade acontece.
var ocorrenciasAno = map[string]float64{
	"mensal":     12,
	"bimestral":  6,
	"trimestral": 4,
	"semestral":  2,
	"anual":      1,
}

// Assinatura — Assinaturas: serviços, ferramentas e plataformas com renovação periódica.
type Assinatura struct {
	ID                     int64     `json:"id"`
	Nome                   string    `json:"nome"`
	Fornecedor             string    `json:"fornecedor"`
	Categoria              string    `json:"categoria"`
	Valor                  float64   `json:"valor"`
	Periodicidade          string    `json:"periodicidade"`
	DataInicio             *string   `json:"data_inicio"`
	ProximaRenovacao       *string   `json:"proxima_renovacao"`
	RenovacaoAutomatica    bool      `json:"renovacao_automatica"`
	DataCancelamento       *string   `json:"data_cancelamento"`
	Status                 string    `json:"status"`
	Observacoes            string    `json:"observacoes"`
	ValorMensalEquivalente float64   `json:"valor_mensal_equivalente"`
	CriadoEm               time.Time `json:"criado_em"`
	AtualizadoEm           time.Time `json:"atualizado_em"`
}

// AssinaturaInput são os dados recebidos no insert e no update.
type AssinaturaInput struct {
	Nome                string  `json:"nome"`
	Fornecedor          string  `json:"fornecedor"`
	Categoria           string  `json:"categoria"`
	Valor               float64 `json:"valor"`
	Periodicidade       string  `json:"periodicidade"`
	DataInicio          *string `json:"data_inicio"`
	ProximaRenovacao    *string `json:"proxima_renovacao"`
	RenovacaoAutomatica *bool   `json:"renovacao_automatica"`
	DataCancelamento    *string `json:"data_cancelamento"`
	Status              string  `json:"status"`
	Observacoes         string  `json:"observacoes"`
}
