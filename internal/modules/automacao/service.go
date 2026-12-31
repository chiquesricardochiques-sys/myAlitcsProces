package automacao

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gestor-api/internal/events"
)

const ttlGatilhos = 5 * time.Minute

type Service struct {
	repo *Repository
	bus  *events.Bus

	mu        sync.RWMutex
	porEvento map[string][]Gatilho
	todos     []Gatilho
	carregado time.Time
}

func NewService(repo *Repository, bus *events.Bus) *Service {
	return &Service{repo: repo, bus: bus}
}

func (s *Service) carregar(ctx context.Context) (map[string][]Gatilho, []Gatilho, error) {
	s.mu.RLock()
	m, todos, ok := s.porEvento, s.todos, s.porEvento != nil && time.Since(s.carregado) < ttlGatilhos
	s.mu.RUnlock()
	if ok {
		return m, todos, nil
	}

	lista, err := s.repo.Gatilhos(ctx)
	if err != nil {
		return nil, nil, err
	}

	novo := make(map[string][]Gatilho, len(lista))
	for _, g := range lista {
		novo[g.Evento] = append(novo[g.Evento], g)
	}

	s.mu.Lock()
	s.porEvento, s.todos, s.carregado = novo, lista, time.Now()
	s.mu.Unlock()

	return novo, lista, nil
}

func (s *Service) Listar(ctx context.Context) ([]Gatilho, error) {
	_, todos, err := s.carregar(ctx)
	return todos, err
}

// Tratar roda para cada evento publicado. Regras de segurança:
//   - só cria sugestões (status sugerido/previsto) ou avança a etapa;
//   - nunca apaga nem altera o que a pessoa escreveu;
//   - sugestões não publicam eventos de domínio, então não há cadeia infinita;
//   - só age em plugins ligados ao projeto.
func (s *Service) Tratar(ctx context.Context, e events.Event) {
	if e.Origem == "automacao" {
		return
	}

	porEvento, _, err := s.carregar(ctx)
	if err != nil {
		log.Printf("automacao: não foi possível carregar os gatilhos: %v", err)
		return
	}

	for _, g := range porEvento[e.Tipo] {
		if err := s.aplicar(ctx, g, e); err != nil {
			log.Printf("automacao: gatilho %d (%s) falhou: %v", g.ID, g.Evento, err)
		}
	}
}

func (s *Service) aplicar(ctx context.Context, g Gatilho, e events.Event) error {
	switch g.Acao {
	case "mudar_etapa":
		avancou, err := s.repo.AvancarEtapa(ctx, e.ProjetoID, g.EtapaSlug)
		if err != nil || !avancou {
			return err
		}
		s.bus.Publish(ctx, events.Event{
			ProjetoID: e.ProjetoID, Tipo: "projeto.etapa_alterada", Origem: "automacao",
			Dados: map[string]any{"para": g.EtapaSlug, "motivo": g.Descricao},
		})

	case "criar_registro":
		ligado, err := s.repo.PluginLigado(ctx, e.ProjetoID, g.pluginID)
		if err != nil || !ligado {
			return err
		}

		origem, _ := e.Dados["titulo"].(string)
		titulo := cortar(substituir(g.Titulo, origem), 200)
		if strings.TrimSpace(titulo) == "" {
			return nil
		}

		repetido, err := s.repo.JaSugerido(ctx, e.ProjetoID, g.tipoID, titulo)
		if err != nil || repetido {
			return err
		}

		var valor *float64
		var data *string
		dados := map[string]any{}

		for chave, bruto := range g.Campos {
			if texto, ok := bruto.(string); ok {
				bruto = substituir(texto, origem)
			}
			switch g.destinoCampo[chave] {
			case "valor":
				if f, ok := bruto.(float64); ok {
					valor = &f
				}
			case "data":
				if t, ok := bruto.(string); ok {
					data = &t
				}
			case "dados":
				dados[chave] = bruto
			}
		}

		if g.CopiaValor {
			if f, ok := e.Dados["valor"].(float64); ok {
				valor = &f
			}
		}

		id, err := s.repo.InserirSugestao(ctx, e.ProjetoID, g, titulo, valor, data, dados, e.Tipo, e.RegistroID)
		if err != nil {
			return err
		}

		s.bus.Publish(ctx, events.Event{
			ProjetoID: e.ProjetoID, Tipo: "gatilho.disparado", Origem: "automacao", RegistroID: id,
			Dados: map[string]any{"descricao": g.Descricao, "plugin": g.PluginSlug, "titulo": titulo, "evento": e.Tipo},
		})
	}

	return nil
}

func substituir(modelo, titulo string) string {
	return strings.ReplaceAll(modelo, "{titulo}", titulo)
}

func cortar(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
