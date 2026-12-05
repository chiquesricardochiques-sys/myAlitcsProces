package recursos

// =====================================================
// CATEGORIAS
// =====================================================

type Categoria struct {
	ID           int64   `json:"id"`
	Nome         string  `json:"nome"`
	Descricao    *string `json:"descricao"`
	Status       string  `json:"status"`
	CriadoEm     string  `json:"criado_em"`
	AtualizadoEm string  `json:"atualizado_em"`
}

type CategoriaInput struct {
	Nome      string  `json:"nome"`
	Descricao *string `json:"descricao"`
	Status    *string `json:"status"`
}

// =====================================================
// RECURSOS
// =====================================================

type Recurso struct {
	ID            int64   `json:"id"`
	CategoriaID   int64   `json:"categoria_id"`
	Nome          string  `json:"nome"`
	Descricao     *string `json:"descricao"`
	Link          *string `json:"link"`
	Observacao    *string `json:"observacao"`
	Ordem         int     `json:"ordem"`
	Status        string  `json:"status"`
	NomeCategoria string  `json:"nome_categoria"`
	TotalItens    int64   `json:"total_itens"`
	CriadoEm      string  `json:"criado_em"`
	AtualizadoEm  string  `json:"atualizado_em"`
}

type RecursoInput struct {
	CategoriaID int64   `json:"categoria_id"`
	Nome        string  `json:"nome"`
	Descricao   *string `json:"descricao"`
	Link        *string `json:"link"`
	Observacao  *string `json:"observacao"`
	Ordem       int     `json:"ordem"`
	Status      *string `json:"status"`
}

type RecursoDetalhe struct {
	Recurso
	Itens          []Item  `json:"itens"`
	TotalInvestido float64 `json:"total_investido"`
}

type FiltrosRecurso struct {
	CategoriaID int64
	Status      string
	Busca       string
}

// =====================================================
// ITENS (unidades físicas)
// =====================================================

type Item struct {
	ID             int64    `json:"id"`
	RecursoID      int64    `json:"recurso_id"`
	Modelo         string   `json:"modelo"`
	Fabricante     *string  `json:"fabricante"`
	Versao         int      `json:"versao"`
	Especificacoes *string  `json:"especificacoes"`
	Codigo         *string  `json:"codigo"`
	NumeroSerie    *string  `json:"numero_serie"`
	DataCompra     *string  `json:"data_compra"`
	ValorCompra    *float64 `json:"valor_compra"`
	Estado         string   `json:"estado"`
	Observacao     *string  `json:"observacao"`
	CriadoEm       string   `json:"criado_em"`
	AtualizadoEm   string   `json:"atualizado_em"`
}

type ItemInput struct {
	RecursoID      int64    `json:"recurso_id"`
	Modelo         string   `json:"modelo"`
	Fabricante     *string  `json:"fabricante"`
	Versao         int      `json:"versao"`      // 0 = automática
	NovaVersao     bool     `json:"nova_versao"` // true = maior versão + 1
	Especificacoes *string  `json:"especificacoes"`
	Codigo         *string  `json:"codigo"`
	NumeroSerie    *string  `json:"numero_serie"`
	DataCompra     *string  `json:"data_compra"`
	ValorCompra    *float64 `json:"valor_compra"`
	Estado         string   `json:"estado"`
	Observacao     *string  `json:"observacao"`
	Quantidade     int      `json:"quantidade"` // só no cadastro
}

type EstadoInput struct {
	Estado string `json:"estado"`
}

type FiltrosItem struct {
	RecursoID int64
	Estado    string
	Versao    int
}

// =====================================================
// VÍNCULOS
// =====================================================

type Vinculo struct {
	ID           int64   `json:"id"`
	RecursoID    int64   `json:"recurso_id"`
	ItemID       *int64  `json:"item_id"`
	ProjetoID    int64   `json:"projeto_id"`
	ProcessoID   *int64  `json:"processo_id"`
	TarefaID     *int64  `json:"tarefa_id"`
	Nivel        string  `json:"nivel"`
	Status       string  `json:"status"`
	DataInicio   *string `json:"data_inicio"`
	DataFim      *string `json:"data_fim"`
	Observacao   *string `json:"observacao"`
	CriadoEm     string  `json:"criado_em"`
	AtualizadoEm string  `json:"atualizado_em"`

	RecursoNome  string  `json:"recurso_nome"`
	ItemModelo   *string `json:"item_modelo"`
	ProjetoNome  string  `json:"projeto_nome"`
	ProcessoNome *string `json:"processo_nome"`
	TarefaNome   *string `json:"tarefa_nome"`
}

type VinculoInput struct {
	RecursoID  int64   `json:"recurso_id"`
	ItemID     *int64  `json:"item_id"`
	AlvoTipo   string  `json:"alvo_tipo"` // projeto | processo | tarefa
	AlvoID     int64   `json:"alvo_id"`
	DataInicio *string `json:"data_inicio"`
	DataFim    *string `json:"data_fim"`
	Observacao *string `json:"observacao"`
}

type VinculoAtualizarInput struct {
	DataInicio *string `json:"data_inicio"`
	DataFim    *string `json:"data_fim"`
	Observacao *string `json:"observacao"`
}

type FiltrosVinculos struct {
	ProjetoID  int64
	ProcessoID int64
	TarefaID   int64
	RecursoID  int64
	ItemID     int64
	Nivel      string
	Status     string
}

// Destino é a hierarquia já resolvida pela API.
type Destino struct {
	ProjetoID  int64
	ProcessoID *int64
	TarefaID   *int64
}

// =====================================================
// OCORRÊNCIAS
// =====================================================

type Ocorrencia struct {
	ID               int64    `json:"id"`
	ItemID           int64    `json:"item_id"`
	RecursoID        int64    `json:"recurso_id"`
	Tipo             string   `json:"tipo"`
	Titulo           string   `json:"titulo"`
	Descricao        *string  `json:"descricao"`
	DataOcorrencia   string   `json:"data_ocorrencia"`
	Prioridade       string   `json:"prioridade"`
	Status           string   `json:"status"`
	Responsavel      *string  `json:"responsavel"`
	ServicoRealizado *string  `json:"servico_realizado"`
	ValorEstimado    *float64 `json:"valor_estimado"`
	ValorFinal       *float64 `json:"valor_final"`
	DataInicioReparo *string  `json:"data_inicio_reparo"`
	DataConclusao    *string  `json:"data_conclusao"`
	Observacao       *string  `json:"observacao"`
	CriadoEm         string   `json:"criado_em"`
	AtualizadoEm     string   `json:"atualizado_em"`
	ItemModelo       string   `json:"item_modelo"`
	RecursoNome      string   `json:"recurso_nome"`
}

type OcorrenciaInput struct {
	ItemID         int64    `json:"item_id"`
	Tipo           string   `json:"tipo"`
	Titulo         string   `json:"titulo"`
	Descricao      *string  `json:"descricao"`
	DataOcorrencia string   `json:"data_ocorrencia"`
	Prioridade     string   `json:"prioridade"`
	Responsavel    *string  `json:"responsavel"`
	ValorEstimado  *float64 `json:"valor_estimado"`
	Observacao     *string  `json:"observacao"`
}

type OcorrenciaAtualizarInput struct {
	Tipo             string   `json:"tipo"`
	Titulo           string   `json:"titulo"`
	Descricao        *string  `json:"descricao"`
	DataOcorrencia   string   `json:"data_ocorrencia"`
	Prioridade       string   `json:"prioridade"`
	Responsavel      *string  `json:"responsavel"`
	ServicoRealizado *string  `json:"servico_realizado"`
	ValorEstimado    *float64 `json:"valor_estimado"`
	ValorFinal       *float64 `json:"valor_final"`
	DataInicioReparo *string  `json:"data_inicio_reparo"`
	DataConclusao    *string  `json:"data_conclusao"`
	Observacao       *string  `json:"observacao"`
}

type StatusOcorrenciaInput struct {
	Status           string   `json:"status"`
	ServicoRealizado *string  `json:"servico_realizado"`
	ValorFinal       *float64 `json:"valor_final"`
	DataInicioReparo *string  `json:"data_inicio_reparo"`
	DataConclusao    *string  `json:"data_conclusao"`
}

type FiltrosOcorrencias struct {
	RecursoID  int64
	ItemID     int64
	Status     string
	Tipo       string
	Prioridade string
}

// =====================================================
// GASTOS
// =====================================================

type Gasto struct {
	ID           int64   `json:"id"`
	RecursoID    int64   `json:"recurso_id"`
	ItemID       *int64  `json:"item_id"`
	OcorrenciaID *int64  `json:"ocorrencia_id"`
	ContaID      *int64  `json:"conta_id"`
	Tipo         string  `json:"tipo"`
	Descricao    string  `json:"descricao"`
	Valor        float64 `json:"valor"`
	DataGasto    string  `json:"data_gasto"`
	Observacao   *string `json:"observacao"`
	CriadoEm     string  `json:"criado_em"`
	RecursoNome  string  `json:"recurso_nome"`
	ItemModelo   *string `json:"item_modelo"`
}

type GastoInput struct {
	RecursoID    int64   `json:"recurso_id"`
	ItemID       *int64  `json:"item_id"`
	OcorrenciaID *int64  `json:"ocorrencia_id"`
	ContaID      *int64  `json:"conta_id"`
	Tipo         string  `json:"tipo"`
	Descricao    string  `json:"descricao"`
	Valor        float64 `json:"valor"`
	DataGasto    string  `json:"data_gasto"`
	Observacao   *string `json:"observacao"`
}

type FiltrosGastos struct {
	RecursoID    int64
	ItemID       int64
	OcorrenciaID int64
	ContaID      int64
	Tipo         string
}

type GastoResumo struct {
	RecursoID   int64   `json:"recurso_id"`
	RecursoNome string  `json:"recurso_nome"`
	Tipo        string  `json:"tipo"`
	Quantidade  int64   `json:"quantidade"`
	Total       float64 `json:"total"`
}