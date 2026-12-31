package aprendizado

// -------------------------------------------------
// Saídas
// -------------------------------------------------

type Item struct {
	ID    uint64 `json:"id"`
	Texto string `json:"texto"`
	Ok    bool   `json:"ok"`
}

type Topico struct {
	ID        uint64  `json:"id"`
	BlocoID   uint64  `json:"bloco_id"`
	Nome      string  `json:"nome"`
	Motivo    string  `json:"motivo"`
	Peso      int     `json:"peso"`
	Divisao   int     `json:"divisao"`
	Concluido bool    `json:"concluido"`
	Pulado    bool    `json:"pulado"`
	DependeID *uint64 `json:"depende_id"`
	Faixa     string  `json:"faixa"`  // essencial | util | depois
	Codigo    string  `json:"codigo"` // A1, A2... ou 1.1, 1.2...
	Fracao    int     `json:"fracao"` // 0-100: quanto já foi feito
	Itens     []Item  `json:"itens"`

	itemSemana string
}

type Bloco struct {
	ID      uint64   `json:"id"`
	Nome    string   `json:"nome"`
	Repete  string   `json:"repete"` // "" | semana
	Codigo  string   `json:"codigo"`
	VezID   *uint64  `json:"vez_id"` // em bloco semanal: o tópico da vez
	Topicos []Topico `json:"topicos"`

	ordem     int
	rodUltimo uint64
	rodSemana string
}

type Encontro struct {
	TemaID   uint64  `json:"tema_id,omitempty"`
	Tipo     string  `json:"tipo"` // e | r | c
	Nome     string  `json:"nome"`
	Data     string  `json:"data"`
	FeitoEm  *string `json:"feito_em"`
	Dias     int     `json:"dias"` // até a data (negativo = atrasado)
	Atrasado bool    `json:"atrasado"`
}

type Nota struct {
	Tipo string `json:"tipo"`
	Nota int    `json:"nota"`
	Data string `json:"data"`
}

type Diario struct {
	ID       uint64 `json:"id"`
	Tipo     string `json:"tipo"`
	Pergunta string `json:"pergunta"`
	Texto    string `json:"texto"`
	Data     string `json:"data"`
}

type Sessao struct {
	ID       uint64  `json:"id"`
	TopicoID *uint64 `json:"topico_id"`
	Minutos  int     `json:"minutos"`
	Data     string  `json:"data"`
}

type Proximo struct {
	TopicoID  uint64 `json:"topico_id"`
	Nome      string `json:"nome"`
	BlocoNome string `json:"bloco_nome"`
	Codigo    string `json:"codigo"`
}

type TemaResumo struct {
	ID            uint64    `json:"id"`
	Nome          string    `json:"nome"`
	Objetivo      string    `json:"objetivo"`
	Cor           int       `json:"cor"`
	PaiID         *uint64   `json:"pai_id"`
	ProjetoID     *uint64   `json:"projeto_id"`
	ProjetoNome   string    `json:"projeto_nome"`
	Progresso     int       `json:"progresso"`
	EstreiaFeita  bool      `json:"estreia_feita"`
	TopicosTotal  int       `json:"topicos_total"`
	TopicosFeitos int       `json:"topicos_feitos"`
	Proximo       *Proximo  `json:"proximo"`
	Encontro      *Encontro `json:"encontro"` // o próximo ainda não feito
	UltimaNota    *int      `json:"ultima_nota"`
	MinutosSemana int       `json:"minutos_semana"`
}

type Horario struct {
	ID         uint64  `json:"id"`
	TemaID     uint64  `json:"tema_id"`
	TemaNome   string  `json:"tema_nome"`
	Cor        int     `json:"cor"`
	TopicoID   *uint64 `json:"topico_id"`
	TopicoNome string  `json:"topico_nome"`
	Data       string  `json:"data"` // dia desta ocorrência
	InicioMin  int     `json:"inicio_min"`
	DuracaoMin int     `json:"duracao_min"`
	Repete     bool    `json:"repete"`
	Feito      bool    `json:"feito"`
}

type Dia struct {
	Data     string    `json:"data"`
	Horarios []Horario `json:"horarios"`
}

type DiaEstudo struct {
	Data    string `json:"data"`
	Minutos int    `json:"minutos"`
}

type Resumo struct {
	Hoje          string       `json:"hoje"`
	Temas         []TemaResumo `json:"temas"`
	AgendaHoje    []Horario    `json:"agenda_hoje"`
	Encontros     []Encontro   `json:"encontros"` // atrasados ou de hoje
	MinutosSemana int          `json:"minutos_semana"`
	SessoesSemana int          `json:"sessoes_semana"`
	Sequencia     int          `json:"sequencia"`
	Dias          []DiaEstudo  `json:"dias"` // últimos 14 dias
	TemasAtivos   int          `json:"temas_ativos"`
}

type TemaCompleto struct {
	TemaResumo
	Motivo      string            `json:"motivo"`
	HorasSemana float64           `json:"horas_semana"`
	DiasSemana  int               `json:"dias_semana"`
	Numeracao   string            `json:"numeracao"`
	MinSessao   int               `json:"min_sessao"`
	Perguntas   map[string]string `json:"perguntas"`
	Blocos      []Bloco           `json:"blocos"`
	Encontros   []Encontro        `json:"encontros"`
	Notas       []Nota            `json:"notas"`
	Diario      []Diario          `json:"diario"`
	Sessoes     []Sessao          `json:"sessoes"`
	Grade       []Horario         `json:"grade"`
}

// -------------------------------------------------
// Entradas
// -------------------------------------------------

type CriarTemaInput struct {
	Nome        string   `json:"nome"`
	Objetivo    string   `json:"objetivo"`
	Motivo      string   `json:"motivo"`
	HorasSemana *float64 `json:"horas_semana"`
	DiasSemana  *int     `json:"dias_semana"`
	Numeracao   string   `json:"numeracao"`
	ProjetoID   *uint64  `json:"projeto_id"`
	PaiID       *uint64  `json:"pai_id"`
	EstreiaEm   string   `json:"estreia_em"`
}

type AtualizarTemaInput struct {
	Nome        *string  `json:"nome"`
	Objetivo    *string  `json:"objetivo"`
	Motivo      *string  `json:"motivo"`
	HorasSemana *float64 `json:"horas_semana"`
	DiasSemana  *int     `json:"dias_semana"`
	Numeracao   *string  `json:"numeracao"`
	Cor         *int     `json:"cor"`
	ProjetoID   *uint64  `json:"projeto_id"` // 0 desfaz o vínculo
	PaiID       *uint64  `json:"pai_id"`     // 0 desfaz
}

type CriarBlocoInput struct {
	Nome    string   `json:"nome"`
	Repete  string   `json:"repete"`
	Topicos []string `json:"topicos"`
}

type AtualizarBlocoInput struct {
	Nome   *string `json:"nome"`
	Repete *string `json:"repete"`
}

type CriarTopicoInput struct {
	Nome    string `json:"nome"`
	Motivo  string `json:"motivo"`
	Peso    *int   `json:"peso"`
	Divisao *int   `json:"divisao"`
}

type AtualizarTopicoInput struct {
	Nome      *string `json:"nome"`
	Motivo    *string `json:"motivo"`
	Peso      *int    `json:"peso"`
	Divisao   *int    `json:"divisao"`
	Concluido *bool   `json:"concluido"`
	Pulado    *bool   `json:"pulado"`
	DependeID *uint64 `json:"depende_id"` // 0 desfaz
	BlocoID   *uint64 `json:"bloco_id"`
}

type CriarItemInput struct {
	Texto string `json:"texto"`
}

type AtualizarItemInput struct {
	Texto *string `json:"texto"`
	Ok    *bool   `json:"ok"`
}

type Resposta struct {
	Pergunta string `json:"pergunta"`
	Texto    string `json:"texto"`
}

type ConcluirEncontroInput struct {
	Nota      *int       `json:"nota"`
	Sintonia  *int       `json:"sintonia"`
	Respostas []Resposta `json:"respostas"`
}

type RemarcarInput struct {
	Data string `json:"data"`
}

type SessaoInput struct {
	TopicoID *uint64 `json:"topico_id"`
	Minutos  int     `json:"minutos"`
	Anotacao string  `json:"anotacao"`
}

type HorarioInput struct {
	TemaID     uint64  `json:"tema_id"`
	TopicoID   *uint64 `json:"topico_id"`
	Data       string  `json:"data"`
	Repete     bool    `json:"repete"`
	InicioMin  int     `json:"inicio_min"`
	DuracaoMin int     `json:"duracao_min"`
	Forcar     bool    `json:"forcar"` // marcar mesmo com choque de horário
}

type MarcaInput struct {
	Data  string `json:"data"`
	Tipo  string `json:"tipo"` // feito | pulado
	Ativo bool   `json:"ativo"`
}
