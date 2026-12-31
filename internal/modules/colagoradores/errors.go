package colaboradores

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
	ErrColaboradorNaoEncontrado = erroNaoEncontrado("colaborador não encontrado")
	ErrAnaliseNaoEncontrada     = erroNaoEncontrado("análise não encontrada")
	ErrRelacaoNaoEncontrada     = erroNaoEncontrado("vínculo não encontrado")
	ErrProjetoNaoEncontrado     = erroNaoEncontrado("projeto não encontrado")
	ErrProcessoNaoEncontrado    = erroNaoEncontrado("processo não encontrado")
	ErrTarefaNaoEncontrada      = erroNaoEncontrado("tarefa não encontrada")

	// 409
	ErrRelacaoDuplicada   = erroConflito("este colaborador já tem vínculo com esse destino; edite o vínculo existente")
	ErrPossuiDependencias = erroConflito("não foi possível excluir: existem registros ligados")

	// 422
	ErrReferenciaInvalida = erroInvalido("referência inválida: confira o colaborador e o destino informados")
)