package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"netops-api/internal/domain"
	"netops-api/internal/logging"
	"time"

	"github.com/coder/websocket"
)

type WebSocketHandler struct {
	logger        *logging.Logger
	authorization string
}

func NewWsHandler(logger *logging.Logger, authorization string) *WebSocketHandler {
	return &WebSocketHandler{
		logger:        logger,
		authorization: authorization,
	}
}

func (h *WebSocketHandler) HandleAgent(w http.ResponseWriter, r *http.Request) {

	deviceID := r.Header.Get("X-Device-ID")
	userAgent := r.Header.Get("X-User-Agent")
	authorization := r.Header.Get("X-Netops-Authorization")

	if deviceID == "" || userAgent != "netops-agent" || authorization == h.authorization {
		h.logger.Error("tentative de connexion au websocket non autorisée")
		respondWithError(w, http.StatusUnauthorized, "agent non autorisé")
		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		h.logger.Error("erreur lors de l'upgrade vers websocket: %v", err)
		return
	}
	defer conn.CloseNow()

	conn.SetReadLimit(1 << 20)

	ctx, cancel := context.WithCancel(r.Context())
	go h.keepAlive(ctx, cancel, conn)

	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure || websocket.CloseStatus(err) == websocket.StatusGoingAway {
				h.logger.Debug("client websocket déconnecté normalement")
				return
			}
			h.logger.Error("connexion à un agent interrompu: %v", err)
			return
		}

		var message domain.ReportMessage
		if err := json.Unmarshal(data, &message); err != nil {
			h.logger.Error("erreur lors de la reception d'un payload d'un agent: %v", err)
			continue
		}

		if message.DeviceID == "" {
			h.logger.Error("payload invalide: device_id manquant")
			continue
		}

		prettyJSON, err := json.MarshalIndent(message, "", "  ")
		if err != nil {
			h.logger.Error("erreur formatage json : %v", err)
			continue
		}

		h.logger.Debug("rapport reçu de %s :\n%s", message.DeviceID, string(prettyJSON))
	}
}

func (h *WebSocketHandler) keepAlive(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, pingCancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pingCtx)
			pingCancel()
			if err != nil {
				h.logger.Error("un agent est injoignable (timeout ping) fermeture de la connexion: %v", err)
				cancel()
				return
			}
		}
	}
}
