package ws

import (
	"log"
	"sync"
)

type Hub struct {
	mu         sync.RWMutex
	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if old, ok := h.clients[client.UID]; ok {
				old.cancel()
				old.Conn.Close()
			}
			h.clients[client.UID] = client
			h.mu.Unlock()
			log.Printf("Client connected: %s (total: %d)", client.UID, len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if existing, ok := h.clients[client.UID]; ok && existing == client {
				delete(h.clients, client.UID)
			}
			h.mu.Unlock()
			log.Printf("Client disconnected: %s (total: %d)", client.UID, len(h.clients))
		}
	}
}
