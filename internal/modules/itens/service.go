package itens

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"gestor-api/internal/events"
	"gestor-api/internal/httpx"
)

var (
	statusValidos      = map[string]bool{"pendente": true, "em_andamento": true, "concluido": true, "arquivado": true}
	prioridadesValidas = map[string]bool{"baixa": true, "media": true, "alta": true}
)

type Service struct {
	repo *Repository
	bus  *events.Bus
}

func NewService(repo *Repository, bus *events.Bus) *Service {
	return &Service{repo: repo, bus: bus}
}

func validarTitulo(t string) error {
	if t == "" {
		return httpx.Invalido("informe o título")
	}
	if utf8.RuneCountInString(t) > 200 {
		return httpx.Invalido("o título pode ter no máximo 200 caracteres")
	}
	return nil
}

func validarPrazo(p string) error {
	if p == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", p); err != nil {
		return httpx.Invalido("prazo inválido (use AAAA-MM-DD)")
	}
	return nil
}

func validarDados(d json.RawMessage) error {
	if len(d) > 0 && !json.Valid(d) {
		return httpx.Invalido("dados precisa ser um JSON válido")
	}
	return nil
}

func (s *Service) Listar(ctx context.Context, projetoID uint64, slug, status string) (*Lista, error) {
	plugin, err := s.repo.PluginLigado(ctx, projetoID, slug)
	if err != nil {
		return nil, err
	}

	todos, err := s.repo.Listar(ctx, projetoID, plugin.ID)
	if err != nil {
		return nil, err
	}

	var resumo Resumo
	itens := make([]Item, 0, len(todos))

	for _, it := range todos {
		resumo.Total++
		switch it.Status {
		case "pendente":
			resumo.Pendente++
		case "em_andamento":
			resumo.EmAndamento++
		case "concluido":
			resumo.Concluido++
		case "arquivado":
			resumo.Arquivado++
		}

		if status == "" || status == it.Status {
			itens = append(itens, it)
		}
	}

	return &Lista{Plugin: *plugin, Resumo: resumo, Itens: itens}, nil
}

func (s *Service) Criar(ctx context.Context, projetoID uint64, slug string, in CriarInput) (*Item, error) {
	titulo := strings.TrimSpace(in.Titulo)
	prioridade := strings.TrimSpace(in.Prioridade)
	if prioridade == "" {
		prioridade = "media"
	}
	prazo := strings.TrimSpace(in.Prazo)

	if err := validarTitulo(titulo); err != nil {
		return nil, err
	}
	if !prioridadesValidas[prioridade] {
		return nil, httpx.Invalido("prioridade inválida (use baixa, media ou alta)")
	}
	if err := validarPrazo(prazo); err != nil {
		return nil, err
	}
	if err := validarDados(in.Dados); err != nil {
		return nil, err
	}

	plugin, err := s.repo.PluginLigado(ctx, projetoID, slug)
	if err != nil {
		return nil, err
	}

	id, err := s.repo.Criar(ctx, projetoID, plugin.ID, titulo, strings.TrimSpace(in.Descricao), prioridade, prazo, in.Dados)
	if err != nil {
		return nil, err
	}

	s.bus.Publish(ctx, events.Event{
		ProjetoID: projetoID, Tipo: "item.criado", Origem: slug,
		Dados: map[string]any{"item_id": id, "titulo": titulo},
	})

	return s.repo.Buscar(ctx, id)
}

func (s *Service) Atualizar(ctx context.Context, id uint64, in AtualizarInput) (*Item, error) {
	it, err := s.repo.Buscar(ctx, id)
	if err != nil {
		return nil, err
	}

	statusAntes := it.Status

	if in.Titulo != nil {
		it.Titulo = strings.TrimSpace(*in.Titulo)
	}
	if in.Descricao != nil {
		it.Descricao = strings.TrimSpace(*in.Descricao)
	}
	if in.Status != nil {
		it.Status = strings.TrimSpace(*in.Status)
	}
	if in.Prioridade != nil {
		it.Prioridade = strings.TrimSpace(*in.Prioridade)
	}
	if in.Prazo != nil {
		p := strings.TrimSpace(*in.Prazo)
		if p == "" {
			it.Prazo = nil
		} else {
			it.Prazo = &p
		}
	}
	if len(in.Dados) > 0 {
		it.Dados = in.Dados
	}

	if err := validarTitulo(it.Titulo); err != nil {
		return nil, err
	}
	if !statusValidos[it.Status] {
		return nil, httpx.Invalido("status inválido (use pendente, em_andamento, concluido ou arquivado)")
	}
	if !prioridadesValidas[it.Prioridade] {
		return nil, httpx.Invalido("prioridade inválida (use baixa, media ou alta)")
	}
	if it.Prazo != nil {
		if err := validarPrazo(*it.Prazo); err != nil {
			return nil, err
		}
	}
	if err := validarDados(it.Dados); err != nil {
		return nil, err
	}

	if err := s.repo.Atualizar(ctx, it); err != nil {
		return nil, err
	}

	// É assim que um plugin "avisa" os outros: sem conhecer ninguém.
	if it.Status == "concluido" && statusAntes != "concluido" {
		s.bus.Publish(ctx, events.Event{
			ProjetoID: it.ProjetoID, Tipo: "item.concluido", Origem: it.PluginSlug,
			Dados: map[string]any{"item_id": it.ID, "titulo": it.Titulo},
		})
	}

	return s.repo.Buscar(ctx, id)
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	ok, err := s.repo.Excluir(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("item")
	}
	return nil
}
