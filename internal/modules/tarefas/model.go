package tarefas

import "time"

// =========================================================
// TAREFAS
// =========================================================

type Tarefa struct {
	ID           int64      `json:"id"`
	ProcessoID   int64      `json:"processo_id"`
	Nome         string     `json:"nome"`
	Descricao    string     `json:"descricao"`
	Status       string     `json:"status"`
	Prioridade   string     `json:"prioridade"`
	Prazo        *string    `json:"prazo"`
	ConcluidaEm *time.Time `json:"concluida_em"`
	Ordem        int        `json:"ordem"`
	CriadoEm    time.Time  `json:"criado_em"`
	AtualizadoEm time.Time  `json:"atualizado_em"`
}

type TarefaInput struct {
	ProcessoID int64  `json:"processo_id"`
	Nome       string `json:"nome"`
	Descricao  string `json:"descricao"`
	Status     string `json:"status"`
	Prioridade string `json:"prioridade"`
	Prazo      string `json:"prazo"`
	Ordem      int    `json:"ordem"`
}

// =========================================================
// RECURSOS
// =========================================================

type Recurso struct {
	ID          int64     `json:"id"`
	ProcessoID  int64     `json:"processo_id"`
	Nome        string    `json:"nome"`
	Descricao   string    `json:"descricao"`
	Tipo        string    `json:"tipo"`
	Link        string    `json:"link"`
	Observacao  string    `json:"observacao"`
	Ordem       int       `json:"ordem"`
	Status      string    `json:"status"`
	CriadoEm   time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

type RecursoInput struct {
	ProcessoID int64  `json:"processo_id"`
	Nome       string `json:"nome"`
	Descricao  string `json:"descricao"`
	Tipo       string `json:"tipo"`
	Link       string `json:"link"`
	Observacao string `json:"observacao"`
	Ordem      int    `json:"ordem"`
	Status     string `json:"status"`
}

// =========================================================
// DICAS
// =========================================================

type Dica struct {
	ID          int64     `json:"id"`
	ProcessoID  int64     `json:"processo_id"`
	Titulo      string    `json:"titulo"`
	Conteudo    string    `json:"conteudo"`
	Ordem       int       `json:"ordem"`
	Status      string    `json:"status"`
	CriadoEm   time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}

type DicaInput struct {
	ProcessoID int64  `json:"processo_id"`
	Titulo     string `json:"titulo"`
	Conteudo   string `json:"conteudo"`
	Ordem     int    `json:"ordem"`
	Status    string `json:"status"`
}

// =========================================================
// AVALIAÇÕES
// =========================================================

type Avaliacao struct {
	ID              int64     `json:"id"`
	ProcessoID      int64     `json:"processo_id"`
	Analise          string    `json:"analise"`
	PontosPositivos   string    `json:"pontos_positivos"`
	Dificuldades     string    `json:"dificuldades"`
	Melhorias       string    `json:"melhorias"`
	ProximosPassos   string    `json:"proximos_passos"`
	DataAvaliacao    time.Time `json:"data_avaliacao"`
	CriadoEm        time.Time `json:"criado_em"`
}

type AvaliacaoInput struct {
	ProcessoID     int64  `json:"processo_id"`
	Analise         string `json:"analise"`
	PontosPositivos string `json:"pontos_positivos"`
	Dificuldades    string `json:"dificuldades"`
	Melhorias      string `json:"melhorias"`
	ProximosPassos string `json:"proximos_passos"`
	DataAvaliacao  string `json:"data_avaliacao"`
}