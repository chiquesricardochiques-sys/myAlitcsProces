package painel

type Rota struct {
	Tela      string `json:"tela"`
	ProjetoID uint64 `json:"projeto_id,omitempty"`
	TemaID    uint64 `json:"tema_id,omitempty"`
	Encontro  string `json:"encontro,omitempty"`
	Aba       string `json:"aba,omitempty"`
}

type Indicador struct {
	ID         string `json:"id"`
	Origem     string `json:"origem"` // projetos | estudo | competencias
	Tipo       string `json:"tipo"`
	Severidade string `json:"severidade"`
	Camada     int    `json:"camada"`
	Titulo     string `json:"titulo"`
	Texto      string `json:"texto"`
	N          int    `json:"n"`
	Projeto    string `json:"projeto,omitempty"`
	Rota       Rota   `json:"rota"`
}

type Semaforo struct {
	Critica int `json:"critica"`
	Atencao int `json:"atencao"`
	Info    int `json:"info"`
}

type Origem struct {
	Origem  string `json:"origem"`
	Nome    string `json:"nome"`
	N       int    `json:"n"`
	Critica int    `json:"critica"`
}

type Painel struct {
	Hoje        string      `json:"hoje"`
	Semaforo    Semaforo    `json:"semaforo"`
	Origens     []Origem    `json:"origens"`
	Indicadores []Indicador `json:"indicadores"`
	Falhas      []string    `json:"falhas"` // fontes que não responderam (ex.: tabela não criada)
}
