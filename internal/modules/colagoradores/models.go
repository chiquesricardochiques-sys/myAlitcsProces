package colaboradores

// =====================================================
// COLABORADORES
// =====================================================

type Colaborador struct {
	ID                  int64   `json:"id"`
	Nome                string  `json:"nome"`
	Descricao           *string `json:"descricao"`
	LocalAtuacao        *string `json:"local_atuacao"`
	Sexo                *string `json:"sexo"`
	CorEnergia          *string `json:"cor_energia"`
	Objetivo            *string `json:"objetivo"`
	Status              string  `json:"status"`
	TotalAnalises       int64   `json:"total_analises"`
	TotalRelacoesAtivas int64   `json:"total_relacoes_ativas"`
	CriadoEm            string  `json:"criado_em"`
	AtualizadoEm        string  `json:"atualizado_em"`
}

type ColaboradorInput struct {
	Nome         string  `json:"nome"`
	Descricao    *string `json:"descricao"`
	LocalAtuacao *string `json:"local_atuacao"`
	Sexo         *string `json:"sexo"`
	CorEnergia   *string `json:"cor_energia"`
	Objetivo     *string `json:"objetivo"`
	Status       *string `json:"status"`
}

type FiltrosColaborador struct {
	Status string
	Busca  string
}

// =====================================================
// ANÁLISES
// =====================================================

type Analise struct {
	ID              int64   `json:"id"`
	ColaboradorID   int64   `json:"colaborador_id"`
	ColaboradorNome string  `json:"colaborador_nome"`
	DataHora        string  `json:"data_hora"`
	Descricao       string  `json:"descricao"`
	Atividade       *string `json:"atividade"`
	Desempenho      *string `json:"desempenho"`
	Resultado       *string `json:"resultado"`
	Dificuldades    *string `json:"dificuldades"`
	Observacoes     *string `json:"observacoes"`
	CriadoEm        string  `json:"criado_em"`
	AtualizadoEm    string  `json:"atualizado_em"`
}

// AnaliseCampos são os campos editáveis (usados no cadastro e na edição).
type AnaliseCampos struct {
	DataHora     *string `json:"data_hora"` // vazio = agora
	Descricao    string  `json:"descricao"`
	Atividade    *string `json:"atividade"`
	Desempenho   *string `json:"desempenho"`
	Resultado    *string `json:"resultado"`
	Dificuldades *string `json:"dificuldades"`
	Observacoes  *string `json:"observacoes"`
}

type AnaliseInput struct {
	ColaboradorID int64 `json:"colaborador_id"`
	AnaliseCampos
}

type FiltrosAnalise struct {
	ColaboradorID int64
	Busca         string
}

// =====================================================
// RELAÇÕES (vínculo com projeto, processo ou tarefa)
// =====================================================

type Relacao struct {
	ID              int64   `json:"id"`
	ColaboradorID   int64   `json:"colaborador_id"`
	ColaboradorNome string  `json:"colaborador_nome"`
	ProjetoID       int64   `json:"projeto_id"`
	ProcessoID      *int64  `json:"processo_id"`
	TarefaID        *int64  `json:"tarefa_id"`
	Nivel           string  `json:"nivel"`
	Funcao          *string `json:"funcao"`
	Descricao       *string `json:"descricao"`
	DataInicio      *string `json:"data_inicio"`
	DataFim         *string `json:"data_fim"`
	Status          string  `json:"status"`
	CriadoEm        string  `json:"criado_em"`
	AtualizadoEm    string  `json:"atualizado_em"`

	ProjetoNome  string  `json:"projeto_nome"`
	ProcessoNome *string `json:"processo_nome"`
	TarefaNome   *string `json:"tarefa_nome"`
}

// RelacaoCampos são os campos editáveis do vínculo.
type RelacaoCampos struct {
	Funcao     *string `json:"funcao"`
	Descricao  *string `json:"descricao"`
	DataInicio *string `json:"data_inicio"`
	DataFim    *string `json:"data_fim"`
	Status     *string `json:"status"`
}

type RelacaoInput struct {
	ColaboradorID int64  `json:"colaborador_id"`
	AlvoTipo      string `json:"alvo_tipo"` // projeto | processo | tarefa
	AlvoID        int64  `json:"alvo_id"`
	RelacaoCampos
}

type StatusRelacaoInput struct {
	Status string `json:"status"`
}

type FiltrosRelacao struct {
	ColaboradorID int64
	ProjetoID     int64
	ProcessoID    int64
	TarefaID      int64
	Nivel         string
	Status        string
}