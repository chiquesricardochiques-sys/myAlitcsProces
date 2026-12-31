package agenda

import "gestor-api/internal/horarios"

type Compromisso struct {
	ID          uint64 `json:"id"`
	Titulo      string `json:"titulo"`
	Categoria   string `json:"categoria"`
	Local       string `json:"local"`
	Obs         string `json:"obs"`
	Obrigatorio bool   `json:"obrigatorio"`
	Data        string `json:"data"`
	Repete      bool   `json:"repete"`
	Ate         string `json:"ate"`
	InicioMin   int    `json:"inicio_min"`
	DuracaoMin  int    `json:"duracao_min"`
}

type Entrada struct {
	Titulo      string `json:"titulo"`
	Categoria   string `json:"categoria"`
	Local       string `json:"local"`
	Obs         string `json:"obs"`
	Obrigatorio bool   `json:"obrigatorio"`
	Data        string `json:"data"`
	Repete      bool   `json:"repete"`
	Ate         string `json:"ate"`
	InicioMin   int    `json:"inicio_min"`
	DuracaoMin  int    `json:"duracao_min"`
	Forcar      bool   `json:"forcar"` // marcar mesmo com choque de horário
}

type MarcaEntrada struct {
	Data   string `json:"data"`
	Estado string `json:"estado"` // feito | pulado | "" (desfaz)
}

type Dia struct {
	Data      string          `json:"data"`
	Itens     []horarios.Item `json:"itens"`
	Conflitos int             `json:"conflitos"`
}

type Semana struct {
	Hoje      string `json:"hoje"`
	De        string `json:"de"`
	Ate       string `json:"ate"`
	Dias      []Dia  `json:"dias"`
	Conflitos int    `json:"conflitos"`
}

var Categorias = map[string]bool{
	"trabalho": true, "saude": true, "familia": true, "estudo": true,
	"financeiro": true, "social": true, "casa": true, "outro": true,
}
