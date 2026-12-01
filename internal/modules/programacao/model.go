
package programacao

import "time"

const (
	StatusAtivo   = "ativo"
	StatusPausado = "pausado"
)

var nomesDia = map[int]string{
	1: "Segunda-feira",
	2: "Terça-feira",
	3: "Quarta-feira",
	4: "Quinta-feira",
	5: "Sexta-feira",
	6: "Sábado",
	7: "Domingo",
}

// Programacao é um bloco de execução recorrente na semana.
type Programacao struct {
	ID             int64     `json:"id"`
	ProjetoID      int64     `json:"projeto_id"`
	ProjetoNome    string    `json:"projeto_nome"`
	ProcessoID     int64     `json:"processo_id"`
	ProcessoNome   string    `json:"processo_nome"`
	DiaSemana     int       `json:"dia_semana"`
	DiaNome       string    `json:"dia_nome"`
	HoraInicio    string    `json:"hora_inicio"`
	HoraFim       string    `json:"hora_fim"`
	DuracaoMinutos int      `json:"duracao_minutos"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"criado_em"`
	UpdatedAt      time.Time `json:"atualizado_em"`
}

// Dados recebidos no insert e no update.
// hora_fim não é enviada: o sistema calcula (hora_inicio + duracao_minutos).
// No update, projeto_id e processo_id são ignorados.
type ProgramacaoInput struct {
	ProjetoID      int64  `json:"projeto_id"`
	ProcessoID     int64  `json:"processo_id"`
	DiaSemana      int    `json:"dia_semana"`
	HoraInicio     string `json:"hora_inicio"`
	DuracaoMinutos int    `json:"duracao_minutos"`
	Status         string `json:"status"`
}

// Filtros opcionais da listagem. Zero significa "sem filtro".
type Filtro struct {
	ProjetoID  int64
	ProcessoID int64
	DiaSemana int
}

// Resposta da rota GET /api/programacao/conflitos
type ResultadoConflitos struct {
	TemConflito bool           `json:"tem_conflito"`
	Conflitos   []Programacao `json:"conflitos"`
}

// Bloco é o horário já validado e calculado pelo service.
type bloco struct {
	ProjetoID  int64
	ProcessoID int64
	DiaSemana int
	Inicio     string
	Fim       string
	Duracao   int
	Status    string
}
