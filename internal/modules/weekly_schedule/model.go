package weeklyschedule

var nomesDia = map[int]string{
	1: "Segunda-feira",
	2: "Terça-feira",
	3: "Quarta-feira",
	4: "Quinta-feira",
	5: "Sexta-feira",
	6: "Sábado",
	7: "Domingo",
}

// Item é um processo programado em um dia/horário.
// Os dados vêm de programacao_semanal + processos + projetos (somente leitura).
type Item struct {
	ID                int64  `json:"id"` // id da programação
	ProjetoID         int64  `json:"projeto_id"`
	ProjetoNome       string `json:"projeto_nome"`
	ProcessoID        int64  `json:"processo_id"`
	ProcessoNome      string `json:"processo_nome"`
	ProcessoDescricao string `json:"processo_descricao"`
	Classificacao     string `json:"classificacao"`
	Ordem             int    `json:"ordem"`
	DiaSemana         int    `json:"dia_semana"`
	DiaNome           string `json:"dia_nome"`
	HoraInicio        string `json:"hora_inicio"`
	HoraFim           string `json:"hora_fim"`
	DuracaoMinutos    int    `json:"duracao_minutos"`
}

// Dia agrupa os processos programados de um dia da semana.
// Data só vem preenchida na visualização por dia, quando a consulta foi feita por data.
type Dia struct {
	Data         string `json:"data,omitempty"`
	DiaSemana    int    `json:"dia_semana"`
	DiaNome      string `json:"dia_nome"`
	Quantidade   int    `json:"quantidade"`
	TotalMinutos int    `json:"total_minutos"`
	Itens        []Item `json:"itens"`
}

// Semana: os sete dias, de segunda a domingo.
type Semana struct {
	Dias []Dia `json:"dias"`
}

type DistribuicaoDia struct {
	DiaSemana    int     `json:"dia_semana"`
	DiaNome      string  `json:"dia_nome"`
	Quantidade   int     `json:"quantidade"`
	TotalMinutos int     `json:"total_minutos"`
	Percentual   float64 `json:"percentual"` // fatia do tempo total da semana
}

type Resumo struct {
	TotalBlocos    int               `json:"total_blocos"`    // horários programados na semana
	TotalProcessos int               `json:"total_processos"` // processos diferentes (um processo pode ter vários horários)
	TotalMinutos   int               `json:"total_minutos"`
	Distribuicao   []DistribuicaoDia `json:"distribuicao"`
}