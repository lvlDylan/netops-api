package realtime

import (
	"context"
	"encoding/json"
	"netops-api/internal/logging"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type DashboardMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type Broadcaster struct {
	logger  *logging.Logger
	mu      sync.RWMutex
	clients map[*websocket.Conn]bool
}

func NewBroadcaster(logger *logging.Logger) *Broadcaster {
	return &Broadcaster{
		logger:  logger,
		clients: make(map[*websocket.Conn]bool),
	}
}

func (b *Broadcaster) AddClient(conn *websocket.Conn) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clients[conn] = true
}

func (b *Broadcaster) RemoveClient(conn *websocket.Conn) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.clients, conn)
}

func (b *Broadcaster) Broadcast(msgType string, payload any) {
	data, err := json.Marshal(&DashboardMessage{
		Type:    msgType,
		Payload: payload,
	})
	if err != nil {
		b.logger.Error("erreur marshall lors du broadcast de %s: %v", msgType, err)
		return
	}

	b.mu.RLock()
	defer b.mu.RUnlock()

	for conn := range b.clients {
		go func(c *websocket.Conn) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
			defer cancel()

			if err := c.Write(ctx, websocket.MessageText, data); err != nil {
				b.logger.Error("erreur envoi dashboard ws: %w", err)
			}
		}(conn)
	}
}
