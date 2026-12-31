package colaboradores

import (
	"context"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

var (
	statusColaborador = []string{"ativo", "inativo", "arquivado"}
	statusRelacao     = []string{"ativo", "concluido", "cancelado"}
	niveisRelacao     = []string{"projeto", "processo", "tarefa"}
)

// =====================================================
// COLABORADORES
// =====================================================

func normalizarColaborador(in *ColaboradorInput) error {
	var err error

	if in.Nome, err = obrigatorioAte(in.Nome, 150, "o nome do colaborador"); err != nil {
		return err
	}
	if in.LocalAtuacao, err = opcionalAte(in.LocalAtuacao, 255, "o local de atuação"); err != nil {
		return err
	}
	if in.Sexo, err = opcionalAte(in.Sexo, 30, "o campo sexo"); err != nil {
		return err
	}
	if in.CorEnergia, err = opcionalAte(in.CorEnergia, 50, "a cor de energia"); err != nil {
		return err
	}

	in.Descricao = limparTexto(in.Descricao)
	in.Objetivo = limparTexto(in.Objetivo)

	return nil
}

func (s *Service) ListarColaboradores(ctx context.Context, f FiltrosColaborador) ([]Colaborador, error) {
	f.Status = minusculo(f.Status)
	f.Busca = strings.TrimSpace(f.Busca)

	if f.Status != "" && !contem(statusColaborador, f.Status) {
		return nil, erroInvalido("status inválido")
	}

	return s.repo.ListarColaboradores(ctx, f)
}

func (s *Service) BuscarColaborador(ctx context.Context, id int64) (*Colaborador, error) {
	if id <= 0 {
		return nil, ErrColaboradorNaoEncontrado
	}

	return s.repo.BuscarColaborador(ctx, id)
}

func (s *Service) CriarColaborador(ctx context.Context, in ColaboradorInput) (*Colaborador, error) {
	if err := normalizarColaborador(&in); err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, "ativo", statusColaborador)
	if err != nil {
		return nil, err
	}

	id, err := s.repo.CriarColaborador(ctx, in, status)
	if err != nil {
		return nil, err
	}

	return s.repo.BuscarColaborador(ctx, id)
}

// AtualizarColaborador substitui os campos enviados; sem status, mantém o atual.
func (s *Service) AtualizarColaborador(ctx context.Context, id int64, in ColaboradorInput) (*Colaborador, error) {
	if id <= 0 {
		return nil, ErrColaboradorNaoEncontrado
	}

	atual, err := s.repo.BuscarColaborador(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := normalizarColaborador(&in); err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, atual.Status, statusColaborador)
	if err != nil {
		return nil, err
	}

	if err := s.repo.AtualizarColaborador(ctx, id, in, status); err != nil {
		return nil, err
	}

	return s.repo.BuscarColaborador(ctx, id)
}

func (s *Service) ExcluirColaborador(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrColaboradorNaoEncontrado
	}

	return s.repo.ExcluirColaborador(ctx, id)
}

// =====================================================
// ANÁLISES
// =====================================================

func normalizarAnalise(c *AnaliseCampos) error {
	descricao := strings.TrimSpace(c.Descricao)
	if descricao == "" {
		return erroInvalido("informe a descrição da análise")
	}
	c.Descricao = descricao

	dataHora, err := normalizarDataHora(c.DataHora, "data_hora")
	if err != nil {
		return err
	}
	c.DataHora = dataHora

	c.Atividade = limparTexto(c.Atividade)
	c.Desempenho = limparTexto(c.Desempenho)
	c.Resultado = limparTexto(c.Resultado)
	c.Dificuldades = limparTexto(c.Dificuldades)
	c.Observacoes = limparTexto(c.Observacoes)

	return nil
}

func (s *Service) ListarAnalises(ctx context.Context, f FiltrosAnalise) ([]Analise, error) {
	f.Busca = strings.TrimSpace(f.Busca)
	return s.repo.ListarAnalises(ctx, f)
}

func (s *Service) BuscarAnalise(ctx context.Context, id int64) (*Analise, error) {
	if id <= 0 {
		return nil, ErrAnaliseNaoEncontrada
	}

	return s.repo.BuscarAnalise(ctx, id)
}

func (s *Service) CriarAnalise(ctx context.Context, in AnaliseInput) (*Analise, error) {
	if in.ColaboradorID <= 0 {
		return nil, erroInvalido("selecione o colaborador")
	}

	if err := normalizarAnalise(&in.AnaliseCampos); err != nil {
		return nil, err
	}

	existe, err := s.repo.ColaboradorExiste(ctx, in.ColaboradorID)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, ErrColaboradorNaoEncontrado
	}

	id, err := s.repo.CriarAnalise(ctx, in.ColaboradorID, in.AnaliseCampos)
	if err != nil {
		return nil, err
	}

	return s.repo.BuscarAnalise(ctx, id)
}

// AtualizarAnalise não troca o colaborador. Sem data_hora, mantém a atual.
func (s *Service) AtualizarAnalise(ctx context.Context, id int64, in AnaliseCampos) (*Analise, error) {
	if id <= 0 {
		return nil, ErrAnaliseNaoEncontrada
	}

	if _, err := s.repo.BuscarAnalise(ctx, id); err != nil {
		return nil, err
	}

	if err := normalizarAnalise(&in); err != nil {
		return nil, err
	}

	if err := s.repo.AtualizarAnalise(ctx, id, in); err != nil {
		return nil, err
	}

	return s.repo.BuscarAnalise(ctx, id)
}

func (s *Service) ExcluirAnalise(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrAnaliseNaoEncontrada
	}

	if _, err := s.repo.BuscarAnalise(ctx, id); err != nil {
		return err
	}

	return s.repo.ExcluirAnalise(ctx, id)
}

// =====================================================
// RELAÇÕES
// =====================================================

func normalizarRelacao(c *RelacaoCampos) error {
	var err error

	if c.Funcao, err = opcionalAte(c.Funcao, 150, "a função"); err != nil {
		return err
	}
	if c.DataInicio, err = normalizarData(c.DataInicio, "data_inicio"); err != nil {
		return err
	}
	if c.DataFim, err = normalizarData(c.DataFim, "data_fim"); err != nil {
		return err
	}

	c.Descricao = limparTexto(c.Descricao)

	return validarOrdemDatas(c.DataInicio, c.DataFim, "data_inicio", "data_fim")
}

func (s *Service) ListarRelacoes(ctx context.Context, f FiltrosRelacao) ([]Relacao, error) {
	f.Nivel = minusculo(f.Nivel)
	f.Status = minusculo(f.Status)

	if f.Nivel != "" && !contem(niveisRelacao, f.Nivel) {
		return nil, erroInvalido("nivel deve ser projeto, processo ou tarefa")
	}
	if f.Status != "" && !contem(statusRelacao, f.Status) {
		return nil, erroInvalido("status deve ser ativo, concluido ou cancelado")
	}

	return s.repo.ListarRelacoes(ctx, f)
}

func (s *Service) BuscarRelacao(ctx context.Context, id int64) (*Relacao, error) {
	if id <= 0 {
		return nil, ErrRelacaoNaoEncontrada
	}

	return s.repo.BuscarRelacao(ctx, id)
}

func (s *Service) CriarRelacao(ctx context.Context, in RelacaoInput) (*Relacao, error) {
	in.AlvoTipo = minusculo(in.AlvoTipo)

	if in.ColaboradorID <= 0 {
		return nil, erroInvalido("selecione o colaborador")
	}
	if !contem(niveisRelacao, in.AlvoTipo) {
		return nil, erroInvalido("alvo_tipo deve ser projeto, processo ou tarefa")
	}
	if in.AlvoID <= 0 {
		return nil, erroInvalido("selecione o destino do vínculo")
	}

	if err := normalizarRelacao(&in.RelacaoCampos); err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, "ativo", statusRelacao)
	if err != nil {
		return nil, err
	}

	existe, err := s.repo.ColaboradorExiste(ctx, in.ColaboradorID)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, ErrColaboradorNaoEncontrado
	}

	if err := s.repo.DestinoExiste(ctx, in.AlvoTipo, in.AlvoID); err != nil {
		return nil, err
	}

	// Só o destino escolhido é gravado; os demais ficam NULL
	// (é o que a regra chk_relacoes_destino exige).
	alvo := in.AlvoID
	var projetoID, processoID, tarefaID *int64

	switch in.AlvoTipo {
	case "projeto":
		projetoID = &alvo
	case "processo":
		processoID = &alvo
	case "tarefa":
		tarefaID = &alvo
	}

	id, err := s.repo.CriarRelacao(ctx, in.ColaboradorID, projetoID, processoID, tarefaID, in.RelacaoCampos, status)
	if err != nil {
		if numeroMySQL(err) == 1062 {
			return nil, ErrRelacaoDuplicada
		}
		return nil, err
	}

	return s.repo.BuscarRelacao(ctx, id)
}

// AtualizarRelacao não troca o destino: para mudar, exclua e crie outro.
func (s *Service) AtualizarRelacao(ctx context.Context, id int64, in RelacaoCampos) (*Relacao, error) {
	if id <= 0 {
		return nil, ErrRelacaoNaoEncontrada
	}

	atual, err := s.repo.BuscarRelacao(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := normalizarRelacao(&in); err != nil {
		return nil, err
	}

	status, err := resolverStatus(in.Status, atual.Status, statusRelacao)
	if err != nil {
		return nil, err
	}

	if err := s.repo.AtualizarRelacao(ctx, id, in, status); err != nil {
		return nil, err
	}

	return s.repo.BuscarRelacao(ctx, id)
}

func (s *Service) AtualizarStatusRelacao(ctx context.Context, id int64, in StatusRelacaoInput) (*Relacao, error) {
	if id <= 0 {
		return nil, ErrRelacaoNaoEncontrada
	}

	status := minusculo(in.Status)
	if !contem(statusRelacao, status) {
		return nil, erroInvalido("status deve ser ativo, concluido ou cancelado")
	}

	if _, err := s.repo.BuscarRelacao(ctx, id); err != nil {
		return nil, err
	}

	if err := s.repo.AtualizarStatusRelacao(ctx, id, status); err != nil {
		return nil, err
	}

	return s.repo.BuscarRelacao(ctx, id)
}

func (s *Service) ExcluirRelacao(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrRelacaoNaoEncontrada
	}

	if _, err := s.repo.BuscarRelacao(ctx, id); err != nil {
		return err
	}

	return s.repo.ExcluirRelacao(ctx, id)
}