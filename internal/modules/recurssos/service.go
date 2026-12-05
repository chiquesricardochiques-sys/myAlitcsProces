package recursos

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

var (
	statusCadastro   = []string{"ativo", "inativo"}
	estadosItem      = []string{"disponivel", "em_uso", "quebrado", "em_manutencao", "descartado", "vendido"}
	alvosVinculo     = []string{"projeto", "processo", "tarefa"}
	statusVinculo    = []string{"ativo", "encerrado"}
	tiposOcorrencia  = []string{"quebra", "defeito", "dano", "falha"}
	prioridades      = []string{"baixa", "media", "alta", "urgente"}
	statusOcorrencia = []string{"aberta", "em_avaliacao", "em_reparo", "resolvida", "descartada"}
	tiposGasto       = []string{"compra", "conserto", "melhoria", "acessorio", "venda", "outro"}
)

func validarTexto(valor string, max int, rotulo string) (string, error) {
	valor = strings.TrimSpace(valor)

	if valor == "" {
		return "", erroInvalido("informe " + rotulo)
	}

	if utf8.RuneCountInString(valor) > max {
		return "", erroInvalido(fmt.Sprintf("%s deve ter no máximo %d caracteres", rotulo, max))
	}

	return valor, nil
}

// =====================================================
// CATEGORIAS
// =====================================================

func (s *Service) ListarCategorias(ctx context.Context, status string) ([]Categoria, error) {
	status = minusculo(status)

	if status != "" && !contem(statusCadastro, status) {
		return nil, erroInvalido("status inválido")
	}

	return s.repo.ListarCategorias(ctx, status)
}

func (s *Service) CriarCategoria(ctx context.Context, in CategoriaInput) (*Categoria, error) {
	nome, err := validarTexto(in.Nome, 100, "o nome da categoria")
	if err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, "ativo")
	if err != nil {
		return nil, err
	}

	id, err := s.repo.CriarCategoria(ctx, nome, limparTexto(in.Descricao), status)
	if err != nil {
		if numeroMySQL(err) == 1062 {
			return nil, ErrCategoriaDuplicada
		}
		return nil, err
	}

	return s.repo.BuscarCategoria(ctx, id)
}

func (s *Service) AtualizarCategoria(ctx context.Context, id int64, in CategoriaInput) (*Categoria, error) {
	if id <= 0 {
		return nil, ErrCategoriaNaoEncontrada
	}

	atual, err := s.repo.BuscarCategoria(ctx, id)
	if err != nil {
		return nil, err
	}

	nome, err := validarTexto(in.Nome, 100, "o nome da categoria")
	if err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, atual.Status)
	if err != nil {
		return nil, err
	}

	descricao := atual.Descricao
	if in.Descricao != nil {
		descricao = limparTexto(in.Descricao)
	}

	if err := s.repo.AtualizarCategoria(ctx, id, nome, descricao, status); err != nil {
		if numeroMySQL(err) == 1062 {
			return nil, ErrCategoriaDuplicada
		}
		return nil, err
	}

	return s.repo.BuscarCategoria(ctx, id)
}

// =====================================================
// RECURSOS
// =====================================================

func (s *Service) ListarRecursos(ctx context.Context, f FiltrosRecurso) ([]Recurso, error) {
	f.Status = minusculo(f.Status)
	f.Busca = strings.TrimSpace(f.Busca)

	if f.Status != "" && !contem(statusCadastro, f.Status) {
		return nil, erroInvalido("status inválido")
	}

	return s.repo.ListarRecursos(ctx, f)
}

func (s *Service) BuscarRecurso(ctx context.Context, id int64) (*RecursoDetalhe, error) {
	if id <= 0 {
		return nil, ErrRecursoNaoEncontrado
	}

	return s.repo.BuscarRecursoDetalhe(ctx, id)
}

func (s *Service) normalizarRecurso(ctx context.Context, in *RecursoInput) error {
	nome, err := validarTexto(in.Nome, 150, "o nome do recurso")
	if err != nil {
		return err
	}

	in.Nome = nome
	in.Descricao = limparTexto(in.Descricao)
	in.Link = limparTexto(in.Link)
	in.Observacao = limparTexto(in.Observacao)

	if in.CategoriaID <= 0 {
		return erroInvalido("selecione uma categoria")
	}

	ativa, err := s.repo.CategoriaAtiva(ctx, in.CategoriaID)
	if err != nil {
		return err
	}
	if !ativa {
		return ErrCategoriaInvalida
	}

	return nil
}

func (s *Service) CriarRecurso(ctx context.Context, in RecursoInput) (*Recurso, error) {
	if err := s.normalizarRecurso(ctx, &in); err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, "ativo")
	if err != nil {
		return nil, err
	}

	id, err := s.repo.CriarRecurso(ctx, in, status)
	if err != nil {
		return nil, err
	}

	return s.repo.BuscarRecurso(ctx, id)
}

func (s *Service) AtualizarRecurso(ctx context.Context, id int64, in RecursoInput) (*Recurso, error) {
	if id <= 0 {
		return nil, ErrRecursoNaoEncontrado
	}

	atual, err := s.repo.BuscarRecurso(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.normalizarRecurso(ctx, &in); err != nil {
		return nil, err
	}

	// Sem status no corpo, mantém o atual (não reativa por engano).
	status, err := resolverStatus(in.Status, atual.Status)
	if err != nil {
		return nil, err
	}

	if err := s.repo.AtualizarRecurso(ctx, id, in, status); err != nil {
		return nil, err
	}

	return s.repo.BuscarRecurso(ctx, id)
}

func (s *Service) ExcluirRecurso(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrRecursoNaoEncontrado
	}

	if _, err := s.repo.BuscarRecurso(ctx, id); err != nil {
		return err
	}

	total, err := s.repo.ContarDependenciasRecurso(ctx, id)
	if err != nil {
		return err
	}
	if total > 0 {
		return ErrPossuiDependencias
	}

	return s.repo.ExcluirRecurso(ctx, id)
}

// =====================================================
// ITENS
// =====================================================

func (s *Service) ListarItens(ctx context.Context, f FiltrosItem) ([]Item, error) {
	f.Estado = minusculo(f.Estado)

	if f.Estado != "" && !contem(estadosItem, f.Estado) {
		return nil, erroInvalido("estado inválido")
	}

	return s.repo.ListarItens(ctx, f)
}

func (s *Service) BuscarItem(ctx context.Context, id int64) (*Item, error) {
	if id <= 0 {
		return nil, ErrItemNaoEncontrado
	}

	return s.repo.BuscarItem(ctx, id)
}

func normalizarItem(in *ItemInput) error {
	modelo, err := validarTexto(in.Modelo, 150, "o modelo do item")
	if err != nil {
		return err
	}

	in.Modelo = modelo
	in.Fabricante = limparTexto(in.Fabricante)
	in.Especificacoes = limparTexto(in.Especificacoes)
	in.Codigo = limparTexto(in.Codigo)
	in.NumeroSerie = limparTexto(in.NumeroSerie)
	in.Observacao = limparTexto(in.Observacao)

	if in.Versao < 0 {
		return erroInvalido("versão deve ser maior que zero")
	}

	if err := validarValorNaoNegativo(in.ValorCompra, "valor_compra"); err != nil {
		return err
	}

	data, err := normalizarData(in.DataCompra, "data_compra")
	if err != nil {
		return err
	}
	in.DataCompra = data

	return nil
}

func (s *Service) CriarItens(ctx context.Context, in ItemInput) ([]Item, error) {
	if in.RecursoID <= 0 {
		return nil, erroInvalido("selecione um recurso")
	}

	if err := normalizarItem(&in); err != nil {
		return nil, err
	}

	if in.Quantidade == 0 {
		in.Quantidade = 1
	}
	if in.Quantidade < 1 || in.Quantidade > 500 {
		return nil, erroInvalido("quantidade deve ficar entre 1 e 500")
	}

	// O código é único: só pode ser informado ao cadastrar uma unidade.
	if in.Quantidade > 1 && in.Codigo != nil {
		return nil, erroInvalido("informe o código apenas ao cadastrar uma unidade por vez")
	}

	in.Estado = minusculo(in.Estado)
	if in.Estado == "" {
		in.Estado = "disponivel"
	}
	if !contem(estadosItem, in.Estado) {
		return nil, erroInvalido("estado inválido")
	}

	status, err := s.repo.StatusRecurso(ctx, in.RecursoID)
	if err != nil {
		return nil, err
	}
	if status != "ativo" {
		return nil, ErrRecursoInativo
	}

	ids, err := s.repo.CriarItens(ctx, in, in.Quantidade)
	if err != nil {
		if numeroMySQL(err) == 1062 {
			return nil, ErrCodigoDuplicado
		}
		return nil, err
	}

	return s.repo.BuscarItensPorIDs(ctx, ids)
}

func (s *Service) AtualizarItem(ctx context.Context, id int64, in ItemInput) (*Item, error) {
	if id <= 0 {
		return nil, ErrItemNaoEncontrado
	}

	atual, err := s.repo.BuscarItem(ctx, id)
	if err != nil {
		return nil, err
	}

	if in.RecursoID != 0 && in.RecursoID != atual.RecursoID {
		return nil, ErrRecursoImutavel
	}

	if err := normalizarItem(&in); err != nil {
		return nil, err
	}

	if err := s.repo.AtualizarItem(ctx, id, in); err != nil {
		if numeroMySQL(err) == 1062 {
			return nil, ErrCodigoDuplicado
		}
		return nil, err
	}

	return s.repo.BuscarItem(ctx, id)
}

func (s *Service) AtualizarEstadoItem(ctx context.Context, id int64, in EstadoInput) (*Item, error) {
	if id <= 0 {
		return nil, ErrItemNaoEncontrado
	}

	estado := minusculo(in.Estado)
	if !contem(estadosItem, estado) {
		return nil, erroInvalido("estado inválido")
	}

	if err := s.repo.AtualizarEstadoItem(ctx, id, estado); err != nil {
		return nil, err
	}

	return s.repo.BuscarItem(ctx, id)
}

// =====================================================
// VÍNCULOS
// =====================================================

func (s *Service) CriarVinculo(ctx context.Context, in VinculoInput) (*Vinculo, error) {
	var err error

	in.AlvoTipo = minusculo(in.AlvoTipo)

	if in.RecursoID <= 0 {
		return nil, erroInvalido("recurso_id inválido")
	}
	if in.AlvoID <= 0 {
		return nil, erroInvalido("alvo_id inválido")
	}
	if !contem(alvosVinculo, in.AlvoTipo) {
		return nil, erroInvalido("alvo_tipo deve ser projeto, processo ou tarefa")
	}
	if in.ItemID != nil && *in.ItemID <= 0 {
		return nil, erroInvalido("item_id inválido")
	}

	if in.DataInicio, err = normalizarData(in.DataInicio, "data_inicio"); err != nil {
		return nil, err
	}
	if in.DataFim, err = normalizarData(in.DataFim, "data_fim"); err != nil {
		return nil, err
	}
	if err = validarOrdemDatas(in.DataInicio, in.DataFim, "data_inicio", "data_fim"); err != nil {
		return nil, err
	}
	in.Observacao = limparTexto(in.Observacao)

	// Recurso precisa existir e estar ativo.
	status, err := s.repo.StatusRecurso(ctx, in.RecursoID)
	if err != nil {
		return nil, err
	}
	if status != "ativo" {
		return nil, ErrRecursoInativo
	}

	// Item precisa ser do recurso e estar utilizável.
	if in.ItemID != nil {
		estado, err := s.repo.EstadoDoItem(ctx, *in.ItemID, in.RecursoID)
		if err != nil {
			return nil, err
		}
		if estado == "descartado" || estado == "vendido" {
			return nil, ErrItemIndisponivel
		}
	}

	// A API descobre os pais: o app manda só o destino mais baixo.
	destino, err := s.repo.ResolverDestino(ctx, in.AlvoTipo, in.AlvoID)
	if err != nil {
		return nil, err
	}

	id, err := s.repo.CriarVinculo(ctx, in, *destino)
	if err != nil {
		if numeroMySQL(err) == 1062 {
			return nil, ErrVinculoDuplicado
		}
		return nil, err
	}

	return s.repo.BuscarVinculo(ctx, id)
}

func (s *Service) ListarVinculos(ctx context.Context, f FiltrosVinculos) ([]Vinculo, error) {
	f.Nivel = minusculo(f.Nivel)
	f.Status = minusculo(f.Status)

	if f.Nivel != "" && !contem(alvosVinculo, f.Nivel) {
		return nil, erroInvalido("nivel deve ser projeto, processo ou tarefa")
	}
	if f.Status != "" && !contem(statusVinculo, f.Status) {
		return nil, erroInvalido("status deve ser ativo ou encerrado")
	}

	return s.repo.ListarVinculos(ctx, f)
}

func (s *Service) BuscarVinculo(ctx context.Context, id int64) (*Vinculo, error) {
	if id <= 0 {
		return nil, ErrVinculoNaoEncontrado
	}

	return s.repo.BuscarVinculo(ctx, id)
}

func (s *Service) AtualizarVinculo(ctx context.Context, id int64, in VinculoAtualizarInput) (*Vinculo, error) {
	var err error

	if id <= 0 {
		return nil, ErrVinculoNaoEncontrado
	}

	if in.DataInicio, err = normalizarData(in.DataInicio, "data_inicio"); err != nil {
		return nil, err
	}
	if in.DataFim, err = normalizarData(in.DataFim, "data_fim"); err != nil {
		return nil, err
	}
	if err = validarOrdemDatas(in.DataInicio, in.DataFim, "data_inicio", "data_fim"); err != nil {
		return nil, err
	}
	in.Observacao = limparTexto(in.Observacao)

	if _, err = s.repo.BuscarVinculo(ctx, id); err != nil {
		return nil, err
	}

	if err = s.repo.AtualizarVinculo(ctx, id, in); err != nil {
		return nil, err
	}

	return s.repo.BuscarVinculo(ctx, id)
}

// EncerrarVinculo é idempotente: encerrar de novo não gera erro.
func (s *Service) EncerrarVinculo(ctx context.Context, id int64) (*Vinculo, error) {
	if id <= 0 {
		return nil, ErrVinculoNaoEncontrado
	}

	if _, err := s.repo.BuscarVinculo(ctx, id); err != nil {
		return nil, err
	}

	if err := s.repo.EncerrarVinculo(ctx, id); err != nil {
		return nil, err
	}

	return s.repo.BuscarVinculo(ctx, id)
}

func (s *Service) ExcluirVinculo(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrVinculoNaoEncontrado
	}

	if _, err := s.repo.BuscarVinculo(ctx, id); err != nil {
		return err
	}

	return s.repo.ExcluirVinculo(ctx, id)
}

// =====================================================
// OCORRÊNCIAS
// =====================================================

func normalizarBaseOcorrencia(tipo, titulo, prioridade, data string) (string, string, string, string, error) {
	tipo = minusculo(tipo)
	prioridade = minusculo(prioridade)

	titulo, err := validarTexto(titulo, 150, "o título da ocorrência")
	if err != nil {
		return "", "", "", "", err
	}

	if !contem(tiposOcorrencia, tipo) {
		return "", "", "", "", erroInvalido("tipo de ocorrência inválido")
	}

	if prioridade == "" {
		prioridade = "media"
	}
	if !contem(prioridades, prioridade) {
		return "", "", "", "", erroInvalido("prioridade inválida")
	}

	dataNormalizada, err := normalizarData(&data, "data_ocorrencia")
	if err != nil {
		return "", "", "", "", err
	}
	if dataNormalizada == nil {
		return "", "", "", "", erroInvalido("informe a data da ocorrência")
	}

	return tipo, titulo, prioridade, *dataNormalizada, nil
}

func (s *Service) ListarOcorrencias(ctx context.Context, f FiltrosOcorrencias) ([]Ocorrencia, error) {
	f.Status = minusculo(f.Status)
	f.Tipo = minusculo(f.Tipo)
	f.Prioridade = minusculo(f.Prioridade)

	if f.Status != "" && !contem(statusOcorrencia, f.Status) {
		return nil, erroInvalido("status de ocorrência inválido")
	}
	if f.Tipo != "" && !contem(tiposOcorrencia, f.Tipo) {
		return nil, erroInvalido("tipo de ocorrência inválido")
	}
	if f.Prioridade != "" && !contem(prioridades, f.Prioridade) {
		return nil, erroInvalido("prioridade inválida")
	}

	return s.repo.ListarOcorrencias(ctx, f)
}

func (s *Service) BuscarOcorrencia(ctx context.Context, id int64) (*Ocorrencia, error) {
	if id <= 0 {
		return nil, ErrOcorrenciaNaoEncontrada
	}

	return s.repo.BuscarOcorrencia(ctx, id)
}

func (s *Service) CriarOcorrencia(ctx context.Context, in OcorrenciaInput) (*Ocorrencia, error) {
	if in.ItemID <= 0 {
		return nil, erroInvalido("item_id inválido")
	}

	var err error

	in.Tipo, in.Titulo, in.Prioridade, in.DataOcorrencia, err =
		normalizarBaseOcorrencia(in.Tipo, in.Titulo, in.Prioridade, in.DataOcorrencia)
	if err != nil {
		return nil, err
	}

	if err = validarValorNaoNegativo(in.ValorEstimado, "valor_estimado"); err != nil {
		return nil, err
	}

	in.Descricao = limparTexto(in.Descricao)
	in.Responsavel = limparTexto(in.Responsavel)
	in.Observacao = limparTexto(in.Observacao)

	id, err := s.repo.CriarOcorrencia(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.BuscarOcorrencia(ctx, id)
}

func (s *Service) AtualizarOcorrencia(ctx context.Context, id int64, in OcorrenciaAtualizarInput) (*Ocorrencia, error) {
	if id <= 0 {
		return nil, ErrOcorrenciaNaoEncontrada
	}

	var err error

	in.Tipo, in.Titulo, in.Prioridade, in.DataOcorrencia, err =
		normalizarBaseOcorrencia(in.Tipo, in.Titulo, in.Prioridade, in.DataOcorrencia)
	if err != nil {
		return nil, err
	}

	if in.DataInicioReparo, err = normalizarData(in.DataInicioReparo, "data_inicio_reparo"); err != nil {
		return nil, err
	}
	if in.DataConclusao, err = normalizarData(in.DataConclusao, "data_conclusao"); err != nil {
		return nil, err
	}
	if err = validarOrdemDatas(in.DataInicioReparo, in.DataConclusao, "data_inicio_reparo", "data_conclusao"); err != nil {
		return nil, err
	}
	if err = validarValorNaoNegativo(in.ValorEstimado, "valor_estimado"); err != nil {
		return nil, err
	}
	if err = validarValorNaoNegativo(in.ValorFinal, "valor_final"); err != nil {
		return nil, err
	}

	in.Descricao = limparTexto(in.Descricao)
	in.Responsavel = limparTexto(in.Responsavel)
	in.ServicoRealizado = limparTexto(in.ServicoRealizado)
	in.Observacao = limparTexto(in.Observacao)

	if _, err = s.repo.BuscarOcorrencia(ctx, id); err != nil {
		return nil, err
	}

	if err = s.repo.AtualizarOcorrencia(ctx, id, in); err != nil {
		return nil, err
	}

	return s.repo.BuscarOcorrencia(ctx, id)
}

func (s *Service) AtualizarStatusOcorrencia(ctx context.Context, id int64, in StatusOcorrenciaInput) (*Ocorrencia, error) {
	var err error

	if id <= 0 {
		return nil, ErrOcorrenciaNaoEncontrada
	}

	in.Status = minusculo(in.Status)
	if !contem(statusOcorrencia, in.Status) {
		return nil, erroInvalido("status de ocorrência inválido")
	}

	if in.DataInicioReparo, err = normalizarData(in.DataInicioReparo, "data_inicio_reparo"); err != nil {
		return nil, err
	}
	if in.DataConclusao, err = normalizarData(in.DataConclusao, "data_conclusao"); err != nil {
		return nil, err
	}
	if err = validarOrdemDatas(in.DataInicioReparo, in.DataConclusao, "data_inicio_reparo", "data_conclusao"); err != nil {
		return nil, err
	}
	if err = validarValorNaoNegativo(in.ValorFinal, "valor_final"); err != nil {
		return nil, err
	}

	in.ServicoRealizado = limparTexto(in.ServicoRealizado)

	if err = s.repo.AtualizarStatusOcorrencia(ctx, id, in); err != nil {
		return nil, err
	}

	return s.repo.BuscarOcorrencia(ctx, id)
}

// =====================================================
// GASTOS
// =====================================================

func (s *Service) ListarGastos(ctx context.Context, f FiltrosGastos) ([]Gasto, error) {
	f.Tipo = minusculo(f.Tipo)

	if f.Tipo != "" && !contem(tiposGasto, f.Tipo) {
		return nil, erroInvalido("tipo de gasto inválido")
	}

	return s.repo.ListarGastos(ctx, f)
}

func (s *Service) CriarGasto(ctx context.Context, in GastoInput) (*Gasto, error) {
	in.Tipo = minusculo(in.Tipo)

	if in.RecursoID <= 0 {
		return nil, erroInvalido("recurso_id inválido")
	}
	if !contem(tiposGasto, in.Tipo) {
		return nil, erroInvalido("tipo de gasto inválido")
	}
	if in.Valor < 0 {
		return nil, erroInvalido("o valor não pode ser negativo")
	}
	if in.ItemID != nil && *in.ItemID <= 0 {
		return nil, erroInvalido("item_id inválido")
	}
	if in.OcorrenciaID != nil && *in.OcorrenciaID <= 0 {
		return nil, erroInvalido("ocorrencia_id inválido")
	}
	if in.ContaID != nil && *in.ContaID <= 0 {
		return nil, erroInvalido("conta_id inválido")
	}

	descricao, err := validarTexto(in.Descricao, 200, "a descrição do gasto")
	if err != nil {
		return nil, err
	}
	in.Descricao = descricao

	data, err := normalizarData(&in.DataGasto, "data_gasto")
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, erroInvalido("informe a data do gasto")
	}
	in.DataGasto = *data

	in.Observacao = limparTexto(in.Observacao)

	// Se algum ID não existir (ou item de outro recurso), o banco responde 1452
	// e a API devolve 422 "referência inválida".
	id, err := s.repo.CriarGasto(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.BuscarGasto(ctx, id)
}

func (s *Service) ExcluirGasto(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrGastoNaoEncontrado
	}

	if _, err := s.repo.BuscarGasto(ctx, id); err != nil {
		return err
	}

	return s.repo.ExcluirGasto(ctx, id)
}

func (s *Service) ResumoGastos(ctx context.Context, recursoID int64) ([]GastoResumo, error) {
	return s.repo.ResumoGastos(ctx, recursoID)
}