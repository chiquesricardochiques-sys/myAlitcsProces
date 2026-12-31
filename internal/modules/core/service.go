package core

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gestor-api/internal/events"
	"gestor-api/internal/httpx"
)

const (
	// Etapas e plugins quase nunca mudam: ficam em memória e a capa deixa de
	// consultar o banco para isso a cada abertura.
	ttlCatalogo   = 5 * time.Minute
	limiteEventos = 15
	maxSugestoes  = 6
)

var statusProjeto = map[string]bool{
	"ativo": true, "pausado": true, "concluido": true, "arquivado": true,
}

type ligacao struct {
	tipo string
	pct  int
}

type catalogo struct {
	etapas      []Etapa
	etapaBySlug map[string]Etapa
	plugins     []Plugin
	bySlug      map[string]Plugin
	rel         map[string]map[string]ligacao // origem -> destino -> tipo e peso
	relacoes    []Relacao
	carregado   time.Time
}

type Service struct {
	repo *Repository
	bus  *events.Bus

	mu  sync.RWMutex
	cat *catalogo
}

func NewService(repo *Repository, bus *events.Bus) *Service {
	return &Service{repo: repo, bus: bus}
}

// -------------------------------------------------
// Catálogo em memória
// -------------------------------------------------

func (s *Service) catalogo(ctx context.Context) (*catalogo, error) {
	s.mu.RLock()
	c := s.cat
	s.mu.RUnlock()

	if c != nil && time.Since(c.carregado) < ttlCatalogo {
		return c, nil
	}

	etapas, err := s.repo.Etapas(ctx)
	if err != nil {
		return nil, err
	}

	plugins, err := s.repo.Plugins(ctx)
	if err != nil {
		return nil, err
	}

	relacoes, err := s.repo.Relacoes(ctx)
	if err != nil {
		return nil, err
	}

	novo := &catalogo{
		etapas:      etapas,
		etapaBySlug: make(map[string]Etapa, len(etapas)),
		plugins:     plugins,
		bySlug:      make(map[string]Plugin, len(plugins)),
		rel:         make(map[string]map[string]ligacao, len(plugins)),
		relacoes:    relacoes,
		carregado:   time.Now(),
	}

	for _, e := range etapas {
		novo.etapaBySlug[e.Slug] = e
	}
	for _, p := range plugins {
		novo.bySlug[p.Slug] = p
	}

	// Cada linha já é direcional (origem -> destino) e traz o próprio pct.
	for _, r := range relacoes {
		if novo.rel[r.Origem] == nil {
			novo.rel[r.Origem] = make(map[string]ligacao)
		}
		novo.rel[r.Origem][r.Destino] = ligacao{tipo: r.Tipo, pct: r.Pct}
	}

	s.mu.Lock()
	s.cat = novo
	s.mu.Unlock()

	return novo, nil
}

func (s *Service) Etapas(ctx context.Context) ([]Etapa, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}
	return c.etapas, nil
}

func (s *Service) Plugins(ctx context.Context) ([]Plugin, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}
	return c.plugins, nil
}

func (s *Service) Plugin(ctx context.Context, slug string) (*PluginDetalhe, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}

	p, ok := c.bySlug[slug]
	if !ok {
		return nil, httpx.NaoEncontrado("plugin")
	}

	det := &PluginDetalhe{Plugin: p, Relacionados: make([]Relacionado, 0, len(c.rel[slug]))}

	for _, outro := range c.plugins { // já ordenado por "ordem"
		lig, ok := c.rel[slug][outro.Slug]
		if !ok {
			continue
		}
		det.Relacionados = append(det.Relacionados, Relacionado{
			Slug: outro.Slug, Nome: outro.Nome, Icone: outro.Icone, Cor: outro.Cor, Tipo: lig.tipo, Pct: lig.pct,
		})
	}

	sort.SliceStable(det.Relacionados, func(i, j int) bool {
		return det.Relacionados[i].Pct > det.Relacionados[j].Pct
	})

	return det, nil
}

// -------------------------------------------------
// Capa
// -------------------------------------------------

func (s *Service) Inicio(ctx context.Context) (*Inicio, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}

	projetos, err := s.repo.ListarProjetos(ctx)
	if err != nil {
		return nil, err
	}

	return &Inicio{Etapas: c.etapas, Plugins: c.plugins, Relacoes: c.relacoes, Projetos: projetos}, nil
}

// -------------------------------------------------
// Projetos
// -------------------------------------------------

func (s *Service) ListarProjetos(ctx context.Context) ([]Projeto, error) {
	return s.repo.ListarProjetos(ctx)
}

func (s *Service) Projeto(ctx context.Context, id uint64) (*ProjetoDetalhe, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}

	p, err := s.repo.BuscarProjeto(ctx, id)
	if err != nil {
		return nil, err
	}

	ligados, err := s.repo.PluginsDoProjeto(ctx, id)
	if err != nil {
		return nil, err
	}

	eventos, err := s.repo.Eventos(ctx, id, limiteEventos)
	if err != nil {
		return nil, err
	}

	ativos := make(map[string]bool, len(ligados))
	for i := range ligados {
		ativos[ligados[i].Slug] = true
		ligados[i].Etapas = c.bySlug[ligados[i].Slug].Etapas // o catálogo já tem as etapas
	}

	return &ProjetoDetalhe{
		Projeto:   *p,
		Plugins:   ligados,
		Sugestoes: sugerir(c, ativos, p.Etapa),
		Eventos:   eventos,
	}, nil
}

// Sugestão, nunca exigência: plugins ainda desligados que fazem sentido
// na etapa atual e/ou combinam com o que já está ligado.
func sugerir(c *catalogo, ativos map[string]bool, etapaSlug string) []Sugestao {
	type pontuado struct {
		s     Sugestao
		score int
	}

	etapa := c.etapaBySlug[etapaSlug]
	candidatos := make([]pontuado, 0, len(c.plugins))

	for _, p := range c.plugins {
		if ativos[p.Slug] {
			continue
		}

		var motivos []string
		score := 0

		for _, e := range p.Etapas {
			if e == etapaSlug {
				motivos = append(motivos, "Útil na etapa "+etapa.Nome)
				score += 2
				break
			}
		}

		var com []string
		for _, outro := range c.plugins {
			if !ativos[outro.Slug] {
				continue
			}
			if lig, ok := c.rel[p.Slug][outro.Slug]; ok {
				com = append(com, outro.Nome)
				if lig.tipo == "forte" {
					score++
				}
			}
		}
		if len(com) > 0 {
			score++
			if len(com) > 2 {
				com = com[:2]
			}
			motivos = append(motivos, "Combina com "+strings.Join(com, " e "))
		}

		if score == 0 {
			continue
		}

		candidatos = append(candidatos, pontuado{
			s:     Sugestao{Plugin: p, Motivo: strings.Join(motivos, " · ")},
			score: score,
		})
	}

	sort.SliceStable(candidatos, func(i, j int) bool { return candidatos[i].score > candidatos[j].score })

	if len(candidatos) > maxSugestoes {
		candidatos = candidatos[:maxSugestoes]
	}

	lista := make([]Sugestao, len(candidatos))
	for i := range candidatos {
		lista[i] = candidatos[i].s
	}

	return lista
}

func validarNome(nome string) error {
	if nome == "" {
		return httpx.Invalido("informe o nome do projeto")
	}
	if utf8.RuneCountInString(nome) > 150 {
		return httpx.Invalido("o nome do projeto pode ter no máximo 150 caracteres")
	}
	return nil
}

func (s *Service) CriarProjeto(ctx context.Context, in CriarProjetoInput) (*ProjetoDetalhe, error) {
	nome := strings.TrimSpace(in.Nome)
	if err := validarNome(nome); err != nil {
		return nil, err
	}

	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}

	vistos := make(map[string]bool, len(in.Plugins))
	ids := make([]uint64, 0, len(in.Plugins))
	slugs := make([]string, 0, len(in.Plugins))

	for _, slug := range in.Plugins {
		slug = strings.TrimSpace(slug)
		if slug == "" || vistos[slug] {
			continue
		}
		p, ok := c.bySlug[slug]
		if !ok {
			return nil, httpx.Invalido("plugin desconhecido: " + slug)
		}
		vistos[slug] = true
		ids = append(ids, p.ID)
		slugs = append(slugs, slug)
	}

	tx, err := s.repo.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	id, err := s.repo.InserirProjeto(ctx, tx, nome, strings.TrimSpace(in.Descricao))
	if err != nil {
		return nil, err
	}

	for _, pid := range ids {
		if err := s.repo.LigarPlugin(ctx, tx, id, pid); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	s.bus.Publish(ctx, events.Event{
		ProjetoID: id, Tipo: "projeto.criado", Origem: "nucleo",
		Dados: map[string]any{"plugins": slugs},
	})

	return s.Projeto(ctx, id)
}

func (s *Service) AtualizarProjeto(ctx context.Context, id uint64, in AtualizarProjetoInput) (*Projeto, error) {
	atual, err := s.repo.BuscarProjeto(ctx, id)
	if err != nil {
		return nil, err
	}

	nome, descricao, status := atual.Nome, atual.Descricao, atual.Status

	if in.Nome != nil {
		nome = strings.TrimSpace(*in.Nome)
	}
	if in.Descricao != nil {
		descricao = strings.TrimSpace(*in.Descricao)
	}
	if in.Status != nil {
		status = strings.TrimSpace(*in.Status)
	}

	if err := validarNome(nome); err != nil {
		return nil, err
	}
	if !statusProjeto[status] {
		return nil, httpx.Invalido("status inválido (use ativo, pausado, concluido ou arquivado)")
	}

	if err := s.repo.AtualizarProjeto(ctx, id, nome, descricao, status); err != nil {
		return nil, err
	}

	if status != atual.Status {
		s.bus.Publish(ctx, events.Event{
			ProjetoID: id, Tipo: "projeto.status_alterado", Origem: "nucleo",
			Dados: map[string]any{"de": atual.Status, "para": status},
		})
	}

	return s.repo.BuscarProjeto(ctx, id)
}

func (s *Service) ExcluirProjeto(ctx context.Context, id uint64) error {
	ok, err := s.repo.ExcluirProjeto(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("projeto")
	}
	return nil
}

// -------------------------------------------------
// Jornada
// -------------------------------------------------

func (s *Service) MudarEtapa(ctx context.Context, id uint64, slug string) (*ProjetoDetalhe, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return nil, err
	}

	slug = strings.TrimSpace(slug)
	etapa, ok := c.etapaBySlug[slug]
	if !ok {
		return nil, httpx.Invalido("etapa inválida")
	}

	atual, err := s.repo.BuscarProjeto(ctx, id)
	if err != nil {
		return nil, err
	}

	if atual.Etapa != slug {
		if err := s.repo.MudarEtapa(ctx, id, etapa.ID); err != nil {
			return nil, err
		}

		s.bus.Publish(ctx, events.Event{
			ProjetoID: id, Tipo: "projeto.etapa_alterada", Origem: "nucleo",
			Dados: map[string]any{"de": atual.Etapa, "para": slug},
		})
	}

	return s.Projeto(ctx, id)
}

// -------------------------------------------------
// Ligar / desligar plugins
// -------------------------------------------------

func (s *Service) LigarPlugin(ctx context.Context, id uint64, slug string) (*ProjetoDetalhe, error) {
	p, err := s.pluginDoProjeto(ctx, id, slug)
	if err != nil {
		return nil, err
	}

	if err := s.repo.LigarPlugin(ctx, s.repo.DB, id, p.ID); err != nil {
		return nil, err
	}

	s.bus.Publish(ctx, events.Event{ProjetoID: id, Tipo: "plugin.ligado", Origem: "nucleo",
		Dados: map[string]any{"plugin": slug}})

	return s.Projeto(ctx, id)
}

func (s *Service) DesligarPlugin(ctx context.Context, id uint64, slug string) (*ProjetoDetalhe, error) {
	p, err := s.pluginDoProjeto(ctx, id, slug)
	if err != nil {
		return nil, err
	}

	if err := s.repo.DesligarPlugin(ctx, id, p.ID); err != nil {
		return nil, err
	}

	s.bus.Publish(ctx, events.Event{ProjetoID: id, Tipo: "plugin.desligado", Origem: "nucleo",
		Dados: map[string]any{"plugin": slug}})

	return s.Projeto(ctx, id)
}

func (s *Service) pluginDoProjeto(ctx context.Context, id uint64, slug string) (Plugin, error) {
	c, err := s.catalogo(ctx)
	if err != nil {
		return Plugin{}, err
	}

	p, ok := c.bySlug[slug]
	if !ok {
		return Plugin{}, httpx.NaoEncontrado("plugin")
	}

	existe, err := s.repo.ProjetoExiste(ctx, id)
	if err != nil {
		return Plugin{}, err
	}
	if !existe {
		return Plugin{}, httpx.NaoEncontrado("projeto")
	}

	return p, nil
}

func (s *Service) Eventos(ctx context.Context, id uint64, limite int) ([]Evento, error) {
	existe, err := s.repo.ProjetoExiste(ctx, id)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, httpx.NaoEncontrado("projeto")
	}

	if limite < 1 || limite > 200 {
		limite = 50
	}

	return s.repo.Eventos(ctx, id, limite)
}
