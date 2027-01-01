package habitos

// O que a pessoa escreve sobre o hábito.
type Entrada struct {
	Nome       string   `json:"nome"`
	Objetivo   string   `json:"objetivo"` // entender | criar | quebrar
	Gatilho    string   `json:"gatilho"`
	Acao       string   `json:"acao"`
	Recompensa string   `json:"recompensa"`
	Ambiente   string   `json:"ambiente"`
	Inicio     string   `json:"inicio"`
	PrazoDias  int      `json:"prazo_dias"`
	Dias       []string `json:"dias"`     // vazio = todo dia
	HoraMin    *int     `json:"hora_min"` // null = sem hora
}

// Uma vez em que o hábito aconteceu, ou um dia em que não aconteceu.
type Registro struct {
	ID          uint64   `json:"id"` // 0 = veio da bolinha da agenda
	Data        string   `json:"data"`
	Aconteceu   bool     `json:"aconteceu"`
	HoraMin     *int     `json:"hora_min"`
	Minutos     *int     `json:"minutos"`
	Pensamento  string   `json:"pensamento"`
	Sentimentos []string `json:"sentimentos"`
	Contextos   []string `json:"contextos"`
}

type Conta struct {
	Nome string `json:"nome"`
	N    int    `json:"n"`
}

// Com esse sentimento (ou situação) o hábito acontece mais ou menos?
type Fator struct {
	Nome  string `json:"nome"`
	ComN  int    `json:"com_n"` // registros com ele em que aconteceu
	Com   int    `json:"com"`
	SemN  int    `json:"sem_n"`
	Sem   int    `json:"sem"`
	Forca string `json:"forca"` // mais | menos | "" (ainda não dá para dizer)
}

type Semana struct {
	Inicio  string `json:"inicio"` // segunda-feira
	Vezes   int    `json:"vezes"`
	Nao     int    `json:"nao"`
	Minutos int    `json:"minutos"`
}

// O retrato do hábito, com os registros dos últimos 90 dias.
type Analise struct {
	Registros    int      `json:"registros"`
	Vezes        int      `json:"vezes"`
	Minutos      int      `json:"minutos"`
	MinutosMedia int      `json:"minutos_media"` // só das vezes com tempo anotado
	Semanas      []Semana `json:"semanas"`
	Faixas       []Conta  `json:"faixas"` // madrugada, manhã, tarde, noite
	DiasSemana   []Conta  `json:"dias_semana"`
	Sentimentos  []Conta  `json:"sentimentos"`
	Contextos    []Conta  `json:"contextos"`
	Fatores      []Fator  `json:"fatores"`
	Agora        int      `json:"agora"` // vezes nos últimos 14 dias
	Antes        int      `json:"antes"` // vezes nos 14 dias anteriores
	Compara      bool     `json:"compara"`
}

type Ponto struct {
	Data  string  `json:"data"`
	Forca float64 `json:"forca"`
}

type Habito struct {
	ID            uint64 `json:"id"`
	CompromissoID uint64 `json:"compromisso_id"`
	Entrada
	Historia  map[string]string `json:"historia"` // pergunta: resposta
	FormadoEm string            `json:"formado_em"`
	Fase      string            `json:"fase"`     // entender | planejado | andamento | formado
	Previsto  string            `json:"previsto"` // quando deve estar formado (ou quebrado)
	Dia       int               `json:"dia"`      // hoje é o dia X de PrazoDias
	Forca     float64           `json:"forca"`    // de 0 a 100: a força do hábito, seja ele bom ou ruim
	Mudou     float64           `json:"mudou"`    // em 7 dias
	Seguidos  int               `json:"seguidos"` // dias seguidos como a pessoa queria
	Curva     []Ponto           `json:"curva"`
	TemHoje   bool              `json:"tem_hoje"` // hoje é dia dele?
	Hoje      string            `json:"hoje"`     // "" | sim | nao
	Registros []Registro        `json:"registros"`
	Analise   Analise           `json:"analise"`
}
