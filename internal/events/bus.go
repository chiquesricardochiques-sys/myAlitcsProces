// Package events: barramento simples, dentro do processo, para os plugins
// "conversarem" sem se conhecer. Quem publica não sabe quem escuta; se
// ninguém escuta, nada acontece e nada quebra.
package events

import (
	"context"
	"log"
	"sync"
)

// Qualquer tipo de evento.
const Todos = "*"

type Event struct {
	ProjetoID uint64         `json:"projeto_id"`
	Tipo      string         `json:"tipo"`   // ex.: "projeto.etapa_alterada", "item.concluido"
	Origem    string         `json:"origem"` // "nucleo" ou o slug do plugin
	Dados     map[string]any `json:"dados,omitempty"`
	// Registro que originou o evento (0 = nenhum).
	RegistroID uint64 `json:"registro_id,omitempty"`
}

type Handler func(ctx context.Context, e Event)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func New() *Bus {
	return &Bus{handlers: make(map[string][]Handler)}
}

// Subscribe registra um handler para um tipo de evento (ou Todos).
func (b *Bus) Subscribe(tipo string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[tipo] = append(b.handlers[tipo], h)
}

// Publish entrega o evento de forma síncrona. Um handler com defeito
// não derruba os outros nem a requisição.
func (b *Bus) Publish(ctx context.Context, e Event) {
	b.mu.RLock()
	lista := append(append([]Handler{}, b.handlers[e.Tipo]...), b.handlers[Todos]...)
	b.mu.RUnlock()

	for _, h := range lista {
		b.chamar(ctx, h, e)
	}
}

func (b *Bus) chamar(ctx context.Context, h Handler, e Event) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("events: handler de %q falhou: %v", e.Tipo, r)
		}
	}()

	h(ctx, e)
}
