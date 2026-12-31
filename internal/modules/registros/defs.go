package registros

import (
	"context"
	"sync"
	"time"
)

const ttlDefs = 5 * time.Minute

// Definições dos plugins (tipos, campos, indicadores, eventos): mudam só
// quando o catálogo muda, então ficam em memória.
type defs struct {
	carregado time.Time

	plugins    map[string]PluginInfo // slug -> info
	pluginID   map[string]uint64
	pluginSlug map[uint64]string

	tipos        map[uint64]*Tipo            // id -> tipo
	tiposDoPlug  map[uint64][]*Tipo          // plugin_id -> tipos em ordem
	tipoPorSlug  map[string]map[string]*Tipo // plugin slug -> tipo slug -> tipo
	indicadores  map[uint64][]IndicadorDef   // plugin_id -> indicadores
	eventosTipo  map[uint64][]EventoDef      // tipo_id -> eventos
	eventosPlug  map[uint64][]EventoDef      // plugin_id -> eventos
	escutaPlugin map[uint64][]Escuta         // plugin_id destino -> gatilhos que ele recebe
}

type cacheDefs struct {
	mu sync.RWMutex
	d  *defs
}

func (s *Service) defs(ctx context.Context) (*defs, error) {
	s.cache.mu.RLock()
	d := s.cache.d
	s.cache.mu.RUnlock()

	if d != nil && time.Since(d.carregado) < ttlDefs {
		return d, nil
	}

	novo, err := s.repo.CarregarDefs(ctx)
	if err != nil {
		return nil, err
	}

	s.cache.mu.Lock()
	s.cache.d = novo
	s.cache.mu.Unlock()

	return novo, nil
}

func (d *defs) tipo(plugin, slug string) *Tipo {
	if m, ok := d.tipoPorSlug[plugin]; ok {
		return m[slug]
	}
	return nil
}

func (t *Tipo) permiteStatus(s string) bool {
	if statusPendente(s) {
		return true
	}
	for _, x := range t.StatusLista {
		if x == s {
			return true
		}
	}
	return false
}
