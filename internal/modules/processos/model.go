
package processos

import "time"

const (
	StatusAtivo     = "ativo"
	StatusPausado   = "pausado"
	StatusConcluido = "concluido"
	StatusArquivado = "arquivado"

	ClassificacaoPadrao = "personalizado"
)

var statusValidos = map[string]bool{
	StatusAtivo:     true,
	StatusPausado:   true,
	StatusConcluido: true,
	StatusArquivado: true,
}

type Processo struct {
	ID            int64     `json:"id"`
	ProjetoID      int64     `json:"projeto_id"`
	Nome           string    `json:"nome"`
	Descricao       string    `json:"descricao"`
	Classificacao   string    `json:"classificacao"`
	Status         string    `json:"status"`
	Ordem          int       `json:"ordem"`
	CriadoEm      time.Time `json:"criado_em"`
	AtualizadoEm   time.Time `json:"atualizado_em"`
}

type ProcessoInput struct {
	ProjetoID     int64  `json:"projeto_id"`
	Nome          string `json:"nome"`
	Descricao     string `json:"descricao"`
	Classificacao string `json:"classificacao"`
	Status        string `json:"status"`
	Ordem        int    `json:"ordem"`
}
