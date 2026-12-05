package recursos

import "net/http"

// Erro é um erro de negócio que já carrega o status HTTP.
type Erro struct {
	Status   int
	Mensagem string
}

func (e *Erro) Error() string { return e.Mensagem }

func erroNaoEncontrado(msg string) *Erro {
	return &Erro{Status: http.StatusNotFound, Mensagem: msg}
}

func erroConflito(msg string) *Erro {
	return &Erro{Status: http.StatusConflict, Mensagem: msg}
}

func erroInvalido(msg string) *Erro {
	return &Erro{Status: http.StatusUnprocessableEntity, Mensagem: msg}
}

var (
	// 404
	ErrCategoriaNaoEncontrada  = erroNaoEncontrado("categoria não encontrada")
	ErrRecursoNaoEncontrado    = erroNaoEncontrado("recurso não encontrado")
	ErrItemNaoEncontrado       = erroNaoEncontrado("item não encontrado")
	ErrVinculoNaoEncontrado    = erroNaoEncontrado("vínculo não encontrado")
	ErrOcorrenciaNaoEncontrada = erroNaoEncontrado("ocorrência não encontrada")
	ErrGastoNaoEncontrado      = erroNaoEncontrado("gasto não encontrado")
	ErrProjetoNaoEncontrado    = erroNaoEncontrado("projeto não encontrado")
	ErrProcessoNaoEncontrado   = erroNaoEncontrado("processo não encontrado")
	ErrTarefaNaoEncontrada     = erroNaoEncontrado("tarefa não encontrada")

	// 409
	ErrCategoriaDuplicada = erroConflito("já existe uma categoria com esse nome")
	ErrCodigoDuplicado    = erroConflito("já existe um item com esse código")
	ErrVinculoDuplicado   = erroConflito("vínculo já cadastrado para esse destino")
	ErrPossuiDependencias = erroConflito("não é possível excluir: existem registros ligados a este recurso")

	// 422
	ErrCategoriaInvalida  = erroInvalido("categoria não encontrada ou inativa")
	ErrRecursoInativo     = erroInvalido("recurso inativo")
	ErrItemInvalido       = erroInvalido("item não encontrado ou não pertence ao recurso informado")
	ErrItemIndisponivel   = erroInvalido("não é permitido usar item descartado ou vendido")
	ErrRecursoImutavel    = erroInvalido("não é permitido trocar o recurso de um item")
	ErrReferenciaInvalida = erroInvalido("referência inválida: confira recurso, item, ocorrência ou conta informados")
)