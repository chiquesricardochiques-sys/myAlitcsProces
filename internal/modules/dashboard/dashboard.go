package dashboard

type DashboardResponse struct {
	Resumo   Resumo             `json:"resumo"`
	Projetos []ProjetoDashboard `json:"projetos"`
	Semana   []DiaDashboard     `json:"semana"`
}

type Resumo struct {
	TotalProjetos      int `json:"total_projetos"`
	ProjetosAtivos     int `json:"projetos_ativos"`
	TotalProcessos     int `json:"total_processos"`
	TotalTarefas       int `json:"total_tarefas"`
	TarefasPendentes   int `json:"tarefas_pendentes"`
	TarefasAndamento   int `json:"tarefas_em_andamento"`
	TarefasConcluidas  int `json:"tarefas_concluidas"`
	TarefasAtrasadas   int `json:"tarefas_atrasadas"`
	MinutosProgramados int `json:"minutos_programados"`
}

type ProjetoDashboard struct {
	ID                 int64  `json:"id"`
	Nome               string `json:"nome"`
	Descricao          string `json:"descricao"`
	Status             string `json:"status"`
	TotalProcessos     int    `json:"total_processos"`
	TotalTarefas       int    `json:"total_tarefas"`
	TarefasConcluidas  int    `json:"tarefas_concluidas"`
	MinutosProgramados int    `json:"minutos_programados"`
}

type DiaDashboard struct {
	DiaSemana    int                    `json:"dia_semana"`
	Nome         string                 `json:"nome"`
	Programacoes []ProgramacaoDashboard `json:"programacoes"`
}

type ProgramacaoDashboard struct {
	ID           int64  `json:"id"`
	ProjetoID    int64  `json:"projeto_id"`
	ProjetoNome  string `json:"projeto_nome"`
	ProcessoID   int64  `json:"processo_id"`
	ProcessoNome string `json:"processo_nome"`
	DiaSemana    int    `json:"dia_semana"`
	HoraInicio   string `json:"hora_inicio"`
	HoraFim      string `json:"hora_fim"`
	Duracao      int    `json:"duracao_minutos"`
	Status       string `json:"status"`
}