package handler

import (
	"net/http"

	"github.com/coder/websocket"
)

func (h *WebSocketHandler) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		h.logger.Error("erreur lors d'une connection WebSocket dashboard: %v", err)
		return
	}
	defer conn.CloseNow()
	h.broadcaster.AddClient(conn)
	defer h.broadcaster.RemoveClient(conn)

	ctx := conn.CloseRead(r.Context())
	<-ctx.Done()
}
