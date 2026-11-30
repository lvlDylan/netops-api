package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"netops-api/internal/domain"
	"netops-api/internal/logging"
	"netops-api/internal/realtime"
	"netops-api/internal/repository"
	"time"

	"github.com/coder/websocket"
)

type WebSocketHandler struct {
	logger        *logging.Logger
	repo          *repository.ReportRepository
	broadcaster   *realtime.Broadcaster
	authorization string
}

func NewWsHandler(broadcaster *realtime.Broadcaster, logger *logging.Logger, repo *repository.ReportRepository, authorization string) *WebSocketHandler {
	return &WebSocketHandler{
		broadcaster:   broadcaster,
		logger:        logger,
		repo:          repo,
		authorization: authorization,
	}
}

func (h *WebSocketHandler) HandleAgent(w http.ResponseWriter, r *http.Request) {

	deviceID := r.Header.Get("X-Device-ID")
	userAgent := r.Header.Get("X-User-Agent")
	authorization := r.Header.Get("X-Netops-Authorization")

	if deviceID == "" || userAgent != "netops-agent" || authorization != h.authorization {
		h.logger.Debug("(agent) %s -- (serveur) %s", authorization, h.authorization)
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
	defer func() {
		err := h.repo.SetOffline(context.Background(), deviceID)
		if err != nil {
			h.logger.Error("erreur lors du passage à offline: %v", err)
		}
	}()

	conn.SetReadLimit(1 << 20)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go h.keepAlive(ctx, cancel, conn)

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure || websocket.CloseStatus(err) == websocket.StatusGoingAway {
				h.broadcaster.Broadcast("device_offline", map[string]any{
					"device_id": deviceID,
				})
				h.logger.Debug("client websocket déconnecté normalement")
				return
			}
			h.logger.Error("connexion à un agent interrompu: %v", err)
			return
		}

		var message domain.WSMessage
		if err := json.Unmarshal(data, &message); err != nil {
			h.logger.Error("erreur lors de la reception d'un message de %s: %v", deviceID, err)
			continue
		}

		switch message.Type {
		case "register":
			var register domain.RegisterMessage
			if err := json.Unmarshal(message.Payload, &register); err != nil {
				h.logger.Error("erreur lors de la réception de register de %s: %v", deviceID, err)
				continue
			}
			register.DeviceID = deviceID

			h.broadcaster.Broadcast("device_online", map[string]any{
				"device_id":  deviceID,
				"hostname":   register.Identity.Hostname,
				"os":         register.Identity.OS,
				"platform":   register.Identity.Platform,
				"arch":       register.Identity.Arch,
				"ip_address": register.Identity.IPAddress,
			})
			if err = h.repo.UpsertDeviceOnRegister(ctx, register); err != nil {
				h.logger.Error("erreur lors de la reception d'un register de %s: %v", deviceID, err)
			}

		case "heartbeat":
			var heartbeat domain.HeartbeatMessage
			if err := json.Unmarshal(message.Payload, &heartbeat); err != nil {
				h.logger.Error("erreur lors de la réception d'un heartbeat de %s: %v", deviceID, err)
				continue
			}
			heartbeat.DeviceID = deviceID

			reportID, err := h.repo.SaveHeartbeat(ctx, heartbeat)
			if err != nil {
				h.logger.Error("erreur lors de la reception d'un heartbeat de %s: %v", deviceID, err)
				return
			}

			if heartbeat.Metrics.DiskMetrics == nil {
				heartbeat.Metrics.DiskMetrics = make([]domain.DiskMetrics, 0)
			}

			h.broadcaster.Broadcast("new_report", domain.Report{
				ID:            int(reportID),
				SendAt:        heartbeat.SendAt,
				DeviceID:      deviceID,
				UptimeSeconds: heartbeat.Metrics.UptimeSeconds,
				Metrics:       heartbeat.Metrics,
			})
		default:
			h.logger.Error("type de message inconnu (%s): %s", deviceID, message.Type)
		}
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
