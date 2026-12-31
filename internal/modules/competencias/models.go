package competencias

type Ponto struct {
	Nota int    `json:"nota"`
	Data string `json:"data"`
	Obs  string `json:"obs"`
}

type UsoPlugin struct {
	Slug  string `json:"slug"`
	Nome  string `json:"nome"`
	Icone string `json:"icone"`
	Cor   string `json:"cor"`
	Pct   int    `json:"pct"`
}

type Competencia struct {
	ID          uint64      `json:"id"`
	AreaID      uint64      `json:"area_id"`
	Nome        string      `json:"nome"`
	Descricao   string      `json:"descricao"`
	Pratica     string      `json:"pratica"`
	Padrao      bool        `json:"padrao"`
	Meta        int         `json:"meta"`
	RevisaoDias int         `json:"revisao_dias"`
	TemaID      *uint64     `json:"tema_id"`
	Nota        *int        `json:"nota"`
	UltimaData  string      `json:"ultima_data"`
	Lacuna      int         `json:"lacuna"`
	Revisao     Revisao     `json:"-"`
	RevStatus   string      `json:"revisao_status"`
	RevProxima  string      `json:"revisao_proxima"`
	RevDias     int         `json:"revisao_dias_ate"`
	Historico   []Ponto     `json:"historico"`
	Usada       []UsoPlugin `json:"usada_em"`
}

type Area struct {
	ID           uint64        `json:"id"`
	Nome         string        `json:"nome"`
	Icone        string        `json:"icone"`
	Cor          string        `json:"cor"`
	Media        float64       `json:"media"` // das competências avaliadas
	Avaliadas    int           `json:"avaliadas"`
	Competencias []Competencia `json:"competencias"`
}

type Resumo struct {
	Total      int      `json:"total"`
	Avaliadas  int      `json:"avaliadas"`
	Media      float64  `json:"media"`
	AbaixoMeta int      `json:"abaixo_meta"`
	Vencidas   int      `json:"vencidas"`
	Breves     int      `json:"breves"`
	Foco       []uint64 `json:"foco"` // ids com a maior distância da meta
}

type Visao struct {
	Hoje   string `json:"hoje"`
	Areas  []Area `json:"areas"`
	Resumo Resumo `json:"resumo"`
}

type PesoPlugin struct {
	CompetenciaID uint64  `json:"competencia_id"`
	Nome          string  `json:"nome"`
	Pct           int     `json:"pct"`
	Nota          *int    `json:"nota"`
	Contribuicao  float64 `json:"contribuicao"` // pct x nota/10
}

type PluginPotencial struct {
	Slug      string       `json:"slug"`
	Nome      string       `json:"nome"`
	Icone     string       `json:"icone"`
	Cor       string       `json:"cor"`
	Potencial float64      `json:"potencial"` // 0-100
	Pesos     []PesoPlugin `json:"pesos"`
}

type AvaliarInput struct {
	Nota int    `json:"nota"`
	Obs  string `json:"obs"`
}

type AtualizarInput struct {
	Meta        *int    `json:"meta"`
	RevisaoDias *int    `json:"revisao_dias"`
	Nome        *string `json:"nome"`
	Descricao   *string `json:"descricao"`
}

type CriarInput struct {
	AreaID    uint64 `json:"area_id"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Pratica   string `json:"pratica"`
	Meta      *int   `json:"meta"`
}
