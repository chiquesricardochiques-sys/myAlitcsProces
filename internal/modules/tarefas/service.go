package tarefas

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNomeObrigatorio      = errors.New("nome obrigatório")
	ErrTituloObrigatorio    = errors.New("titulo obrigatório")
	ErrConteudoObrigatorio  = errors.New("conteúdo obrigatório")
	ErrAnaliseObrigatoria   = errors.New("análise obrigatória")
	ErrProcessoObrigatorio  = errors.New("processo_id obrigatório")
	ErrProcessoInexistente  = errors.New("processo não encontrado")
	ErrNaoEncontrado        = errors.New("registro não encontrado")
	ErrNomeMuitoLongo       = errors.New("nome pode ter no máximo 150 caracteres")
	ErrTituloMuitoLongo     = errors.New("titulo pode ter no máximo 150 caracteres")
	ErrStatusTarefaInvalido = errors.New("status de tarefa inválido")
	ErrPrioridadeInvalida   = errors.New("prioridade inválida")
	ErrPrazoInvalido       = errors.New("prazo inválido")
	ErrStatusRecursoInvalido = errors.New("status de recurso inválido")
	ErrStatusDicaInvalido   = errors.New("status de dica inválido")
	ErrDataAvaliacaoInvalida = errors.New("data de avaliação inválida")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// =========================================================
// PROCESSO
// =========================================================

func (s *Service) validarProcesso(ctx context.Context, processoID int64) error {
	if processoID <= 0 {
		return ErrProcessoObrigatorio
	}

	existe, err := s.repo.ProcessoExiste(ctx, processoID)
	if err != nil {
		return err
	}

	if !existe {
		return ErrProcessoInexistente
	}

	return nil
}

// =========================================================
// TAREFAS
// =========================================================

func normalizarTarefa(in *TarefaInput) error {
	in.Nome = strings.TrimSpace(in.Nome)
	in.Descricao = strings.TrimSpace(in.Descricao)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	in.Prioridade = strings.ToLower(strings.TrimSpace(in.Prioridade))
	in.Prazo = strings.TrimSpace(in.Prazo)

	if in.Nome == "" {
		return ErrNomeObrigatorio
	}

	if utf8.RuneCountInString(in.Nome) > 150 {
		return ErrNomeMuitoLongo
	}

	if in.Status == "" {
		in.Status = "pendente"
	}

	statusValidos := map[string]bool{
		"pendente":     true,
		"em_andamento": true,
		"concluida":   true,
		"cancelada":    true,
	}

	if !statusValidos[in.Status] {
		return ErrStatusTarefaInvalido
	}

	if in.Prioridade == "" {
		in.Prioridade = "media"
	}

	prioridadesValidas := map[string]bool{
		"baixa": true,
		"media": true,
		"alta":  true,
	}

	if !prioridadesValidas[in.Prioridade] {
		return ErrPrioridadeInvalida
	}

	if in.Prazo != "" {
		data, err := time.Parse("2006-01-02", in.Prazo)
		if err != nil || data.Format("2006-01-02") != in.Prazo {
			return ErrPrazoInvalido
		}
	}

	return nil
}

func (s *Service) InsertTarefa(ctx context.Context, in TarefaInput) (*Tarefa, error) {
	if err := s.validarProcesso(ctx, in.ProcessoID); err != nil {
		return nil, err
	}

	if err := normalizarTarefa(&in); err != nil {
		return nil, err
	}

	id, err := s.repo.InsertTarefa(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.GetTarefa(ctx, id)
}

func (s *Service) UpdateTarefa(ctx context.Context, id int64, in TarefaInput) (*Tarefa, error) {
	if err := normalizarTarefa(&in); err != nil {
		return nil, err
	}

	found, err := s.repo.UpdateTarefa(ctx, id, in)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrNaoEncontrado
	}

	return s.repo.GetTarefa(ctx, id)
}

func (s *Service) DeleteTarefa(ctx context.Context, id int64) error {
	return s.repo.DeleteTarefa(ctx, id)
}

func (s *Service) GetTarefa(ctx context.Context, id int64) (*Tarefa, error) {
	item, err := s.repo.GetTarefa(ctx, id)
	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, ErrNaoEncontrado
	}

	return item, nil
}

func (s *Service) ListTarefas(ctx context.Context, processoID int64) ([]Tarefa, error) {
	if err := s.validarProcesso(ctx, processoID); err != nil {
		return nil, err
	}

	return s.repo.ListTarefas(ctx, processoID)
}

// =========================================================
// RECURSOS
// =========================================================

func normalizarRecurso(in *RecursoInput) error {
	in.Nome = strings.TrimSpace(in.Nome)
	in.Descricao = strings.TrimSpace(in.Descricao)
	in.Tipo = strings.TrimSpace(in.Tipo)
	in.Link = strings.TrimSpace(in.Link)
	in.Observacao = strings.TrimSpace(in.Observacao)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))

	if in.Nome == "" {
		return ErrNomeObrigatorio
	}

	if utf8.RuneCountInString(in.Nome) > 150 {
		return ErrNomeMuitoLongo
	}

	if in.Tipo == "" {
		in.Tipo = "outro"
	}

	if in.Status == "" {
		in.Status = "ativo"
	}

	if in.Status != "ativo" && in.Status != "inativo" {
		return ErrStatusRecursoInvalido
	}

	return nil
}

func (s *Service) InsertRecurso(ctx context.Context, in RecursoInput) (*Recurso, error) {
	if err := s.validarProcesso(ctx, in.ProcessoID); err != nil {
		return nil, err
	}

	if err := normalizarRecurso(&in); err != nil {
		return nil, err
	}

	id, err := s.repo.InsertRecurso(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.GetRecurso(ctx, id)
}

func (s *Service) UpdateRecurso(ctx context.Context, id int64, in RecursoInput) (*Recurso, error) {
	if err := normalizarRecurso(&in); err != nil {
		return nil, err
	}

	found, err := s.repo.UpdateRecurso(ctx, id, in)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrNaoEncontrado
	}

	return s.repo.GetRecurso(ctx, id)
}

func (s *Service) DeleteRecurso(ctx context.Context, id int64) error {
	return s.repo.DeleteRecurso(ctx, id)
}

func (s *Service) GetRecurso(ctx context.Context, id int64) (*Recurso, error) {
	item, err := s.repo.GetRecurso(ctx, id)
	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, ErrNaoEncontrado
	}

	return item, nil
}

func (s *Service) ListRecursos(ctx context.Context, processoID int64) ([]Recurso, error) {
	if err := s.validarProcesso(ctx, processoID); err != nil {
		return nil, err
	}

	return s.repo.ListRecursos(ctx, processoID)
}

// =========================================================
// DICAS
// =========================================================

func normalizarDica(in *DicaInput) error {
	in.Titulo = strings.TrimSpace(in.Titulo)
	in.Conteudo = strings.TrimSpace(in.Conteudo)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))

	if in.Titulo == "" {
		return ErrTituloObrigatorio
	}

	if utf8.RuneCountInString(in.Titulo) > 150 {
		return ErrTituloMuitoLongo
	}

	if in.Conteudo == "" {
		return ErrConteudoObrigatorio
	}

	if in.Status == "" {
		in.Status = "ativo"
	}

	if in.Status != "ativo" && in.Status != "inativo" {
		return ErrStatusDicaInvalido
	}

	return nil
}

func (s *Service) InsertDica(ctx context.Context, in DicaInput) (*Dica, error) {
	if err := s.validarProcesso(ctx, in.ProcessoID); err != nil {
		return nil, err
	}

	if err := normalizarDica(&in); err != nil {
		return nil, err
	}

	id, err := s.repo.InsertDica(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.GetDica(ctx, id)
}

func (s *Service) UpdateDica(ctx context.Context, id int64, in DicaInput) (*Dica, error) {
	if err := normalizarDica(&in); err != nil {
		return nil, err
	}

	found, err := s.repo.UpdateDica(ctx, id, in)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrNaoEncontrado
	}

	return s.repo.GetDica(ctx, id)
}

func (s *Service) DeleteDica(ctx context.Context, id int64) error {
	return s.repo.DeleteDica(ctx, id)
}

func (s *Service) GetDica(ctx context.Context, id int64) (*Dica, error) {
	item, err := s.repo.GetDica(ctx, id)
	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, ErrNaoEncontrado
	}

	return item, nil
}

func (s *Service) ListDicas(ctx context.Context, processoID int64) ([]Dica, error) {
	if err := s.validarProcesso(ctx, processoID); err != nil {
		return nil, err
	}

	return s.repo.ListDicas(ctx, processoID)
}

// =========================================================
// AVALIAÇÕES
// =========================================================

func normalizarAvaliacao(in *AvaliacaoInput) error {
	in.Analise = strings.TrimSpace(in.Analise)
	in.PontosPositivos = strings.TrimSpace(in.PontosPositivos)
	in.Dificuldades = strings.TrimSpace(in.Dificuldades)
	in.Melhorias = strings.TrimSpace(in.Melhorias)
	in.ProximosPassos = strings.TrimSpace(in.ProximosPassos)
	in.DataAvaliacao = strings.TrimSpace(in.DataAvaliacao)

	if in.Analise == "" {
		return ErrAnaliseObrigatoria
	}

	if in.DataAvaliacao != "" {
		if _, err := parseDataAvaliacao(in.DataAvaliacao); err != nil {
			return ErrDataAvaliacaoInvalida
		}
	}

	return nil
}

func (s *Service) InsertAvaliacao(ctx context.Context, in AvaliacaoInput) (*Avaliacao, error) {
	if err := s.validarProcesso(ctx, in.ProcessoID); err != nil {
		return nil, err
	}

	if err := normalizarAvaliacao(&in); err != nil {
		return nil, err
	}

	id, err := s.repo.InsertAvaliacao(ctx, in)
	if err != nil {
		return nil, err
	}

	return s.repo.GetAvaliacao(ctx, id)
}

func (s *Service) UpdateAvaliacao(ctx context.Context, id int64, in AvaliacaoInput) (*Avaliacao, error) {
	if err := normalizarAvaliacao(&in); err != nil {
		return nil, err
	}

	found, err := s.repo.UpdateAvaliacao(ctx, id, in)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrNaoEncontrado
	}

	return s.repo.GetAvaliacao(ctx, id)
}

func (s *Service) DeleteAvaliacao(ctx context.Context, id int64) error {
	return s.repo.DeleteAvaliacao(ctx, id)
}

func (s *Service) GetAvaliacao(ctx context.Context, id int64) (*Avaliacao, error) {
	item, err := s.repo.GetAvaliacao(ctx, id)
	if err != nil {
		return nil, err
	}

	if item == nil {
		return nil, ErrNaoEncontrado
	}

	return item, nil
}

func (s *Service) ListAvaliacoes(ctx context.Context, processoID int64) ([]Avaliacao, error) {
	if err := s.validarProcesso(ctx, processoID); err != nil {
		return nil, err
	}

	return s.repo.ListAvaliacoes(ctx, processoID)
}