package programacao

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrProjetoObrigatorio   = errors.New("o campo projeto_id é obrigatório")
	ErrProcessoObrigatorio  = errors.New("o campo processo_id é obrigatório")
	ErrDiaInvalido          = errors.New("dia_semana deve ser de 1 (segunda) a 7 (domingo)")
	ErrHoraInvalida         = errors.New("hora_inicio inválida (use HH:MM, ex: 08:00)")
	ErrDuracaoInvalida      = errors.New("duracao_minutos deve ser maior que zero")
	ErrPassaMeiaNoite       = errors.New("o horário não pode passar da meia-noite (24:00)")
	ErrStatusInvalido       = errors.New("status inválido (use: ativo ou pausado)")
	ErrProjetoNaoEncontrado = errors.New("projeto não encontrado")
	ErrProcessoNaoEncontrado = errors.New("processo não encontrado neste projeto")
	ErrNaoEncontrado        = errors.New("programação não encontrada")
)

// ConflitoError carrega os blocos que colidem com o horário pedido.
type ConflitoError struct {
	Conflitos []Programacao
}

func (e *ConflitoError) Error() string {
	return "conflito de horário com outro processo já programado"
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// parseHora converte "HH:MM" em minutos desde 00:00.
func parseHora(s string) (int, error) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return 0, ErrHoraInvalida
	}
	return t.Hour()*60 + t.Minute(), nil
}

// horaSQL converte minutos em "HH:MM:00" (1440 vira "24:00:00", válido no TIME do MySQL).
func horaSQL(min int) string {
	return fmt.Sprintf("%02d:%02d:00", min/60, min%60)
}

// montarBloco valida os dados e calcula a hora final: início + duração.
func montarBloco(dia int, horaInicio string, duracao int, status string) (bloco, error) {
	if dia < 1 || dia > 7 {
		return bloco{}, ErrDiaInvalido
	}

	ini, err := parseHora(horaInicio)
	if err != nil {
		return bloco{}, err
	}

	if duracao <= 0 {
		return bloco{}, ErrDuracaoInvalida
	}

	fim := ini + duracao
	if fim > 24*60 {
		return bloco{}, ErrPassaMeiaNoite
	}

	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" {
		status = StatusAtivo
	}
	if status != StatusAtivo && status != StatusPausado {
		return bloco{}, ErrStatusInvalido
	}

	return bloco{
		DiaSemana: dia,
		Inicio:    horaSQL(ini),
		Fim:       horaSQL(fim),
		Duracao:   duracao,
		Status:    status,
	}, nil
}

func (s *Service) Insert(ctx context.Context, in ProgramacaoInput) (*Programacao, error) {
	if in.ProjetoID <= 0 {
		return nil, ErrProjetoObrigatorio
	}
	if in.ProcessoID <= 0 {
		return nil, ErrProcessoObrigatorio
	}

	b, err := montarBloco(in.DiaSemana, in.HoraInicio, in.DuracaoMinutos, in.Status)
	if err != nil {
		return nil, err
	}
	b.ProjetoID = in.ProjetoID
	b.ProcessoID = in.ProcessoID

	existe, err := s.repo.ProjetoExiste(ctx, in.ProjetoID)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, ErrProjetoNaoEncontrado
	}

	doProjeto, err := s.repo.ProcessoDoProjeto(ctx, in.ProcessoID, in.ProjetoID)
	if err != nil {
		return nil, err
	}
	if !doProjeto {
		return nil, ErrProcessoNaoEncontrado
	}

	id, conflitos, err := s.repo.Criar(ctx, b)
	if err != nil {
		return nil, err
	}
	if len(conflitos) > 0 {
		return nil, &ConflitoError{Conflitos: conflitos}
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in ProgramacaoInput) (*Programacao, error) {
	b, err := montarBloco(in.DiaSemana, in.HoraInicio, in.DuracaoMinutos, in.Status)
	if err != nil {
		return nil, err
	}

	encontrado, conflitos, err := s.repo.Atualizar(ctx, id, b)
	if err != nil {
		return nil, err
	}
	if !encontrado {
		return nil, ErrNaoEncontrado
	}
	if len(conflitos) > 0 {
		return nil, &ConflitoError{Conflitos: conflitos}
	}
	return s.repo.GetByID(ctx, id)
}

// ListAll devolve a grade global; os filtros são opcionais.
func (s *Service) ListAll(ctx context.Context, f Filtro) ([]Programacao, error) {
	if f.DiaSemana != 0 && (f.DiaSemana < 1 || f.DiaSemana > 7) {
		return nil, ErrDiaInvalido
	}
	return s.repo.ListAll(ctx, f)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*Programacao, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNaoEncontrado
	}
	return p, nil
}

// VerificarConflitos só consulta: serve para a tela avisar antes de salvar.
// ignorarID > 0 desconsidera o próprio bloco (útil na edição).
func (s *Service) VerificarConflitos(ctx context.Context, dia int, horaInicio string, duracao int, ignorarID int64) (*ResultadoConflitos, error) {
	b, err := montarBloco(dia, horaInicio, duracao, StatusAtivo)
	if err != nil {
		return nil, err
	}

	conflitos, err := s.repo.Conflitos(ctx, dia, b.Inicio, b.Fim, ignorarID)
	if err != nil {
		return nil, err
	}
	return &ResultadoConflitos{TemConflito: len(conflitos) > 0, Conflitos: conflitos}, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	ok, err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNaoEncontrado
	}
	return nil
}