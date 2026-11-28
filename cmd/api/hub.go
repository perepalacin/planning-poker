package main

import (
	"bytes"
	"context"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/coder/websocket"
)

type hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

func newHub() *hub {
	return &hub{
		clients: make(map[*websocket.Conn]struct{}),
	}
}

func (h *hub) add(c *websocket.Conn) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *hub) delete(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

func (h *hub) broadcastTemplate(ctx context.Context, component templ.Component) error {
	var buf bytes.Buffer
	if err := component.Render(ctx, &buf); err != nil {
		return err
	}

	payload := buf.Bytes()
	var stale []*websocket.Conn

	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		writeCtx, cancel := context.WithTimeout(ctx, time.Second*5)
		err := c.Write(writeCtx, websocket.MessageText, payload)
		cancel()
		if err != nil {
			stale = append(stale, c)
		}
	}

	if len(stale) > 0 {
		h.mu.Lock()
		for _, c := range stale {
			delete(h.clients, c)
			h.mu.Unlock()
		}
	}

	return nil
}
