package handler

import (
	"encoding/json"
	"net/http"
	"netops-api/internal/logging"
	"netops-api/internal/repository"
)

type ReportHandler struct {
	logger  *logging.Logger
	repo    *repository.ReportRepository
	avgRepo *repository.AverageRepository
}

func NewReportHandler(logger *logging.Logger, repo *repository.ReportRepository, avgRepo *repository.AverageRepository) *ReportHandler {
	return &ReportHandler{
		logger:  logger,
		repo:    repo,
		avgRepo: avgRepo,
	}
}

// Deprecated -- Now using WebSocket communication
//func (h *ReportHandler) InsertReport(w http.ResponseWriter, r *http.Request) {
//	var req domain.ReportMessage
//
//	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
//		respondWithError(w, http.StatusBadRequest, "payload invalide")
//		return
//	}
//
//	if req.DeviceID == "" {
//		respondWithError(w, http.StatusBadRequest, "payload invalide")
//		return
//	}
//
//	if err := h.repo.SaveReport(r.Context(), req); err != nil {
//		h.logger.Error("échec de la sauvegarde en DB pour la machine (%s): %v", req.DeviceID, err)
//		respondWithError(w, http.StatusServiceUnavailable, "erreur lors de l'insertion en base")
//		return
//	}
//
//	h.logger.Info("nouveau rapport reçu pour la machine (%s)", req.DeviceID)
//	w.Header().Set("Content-Type", "application/json")
//	w.WriteHeader(http.StatusCreated)
//	_ = json.NewEncoder(w).Encode(map[string]string{"status": "created"})
//}

func (h *ReportHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	reports, err := h.repo.GetReports(r.Context())
	if err != nil {
		h.logger.Error("échec de la récupération des historiques: %v", err)
		respondWithError(w, http.StatusServiceUnavailable, "erreur lors de la récupération des historiques")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(reports)
}

//GetReportByID Deprecated
//func (h *ReportHandler) GetReportByID(w http.ResponseWriter, r *http.Request) {
//	id := r.PathValue("id")
//	report, err := h.repo.GetReportByID(r.Context(), id)
//	if err != nil {
//		h.logger.Error("échec de la récupération de l'historique (%s): %v", id, err)
//		respondWithError(w, http.StatusServiceUnavailable, "erreur lors de la récupération du report "+id)
//		return
//	}
//
//	if report == nil {
//		respondWithError(w, http.StatusNotFound, "report introuvable")
//		return
//	}
//
//	w.Header().Set("Content-Type", "application/json")
//	w.WriteHeader(http.StatusOK)
//	_ = json.NewEncoder(w).Encode(report)
//}

func (h *ReportHandler) GetReportByDeviceID(w http.ResponseWriter, r *http.Request) {
	deviceID := r.PathValue("deviceID")
	reports, err := h.repo.GetReportByDeviceID(r.Context(), deviceID)
	if err != nil {
		h.logger.Error("échec de la récupération de l'historique de la machine (%s): %v", deviceID, err)
		respondWithError(w, http.StatusServiceUnavailable, "erreur lors de la récupération des reports de "+deviceID)
		return
	}

	if reports == nil {
		respondWithError(w, http.StatusNotFound, "report introuvable")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(reports)
}

func (h *ReportHandler) GetAverageReport(w http.ResponseWriter, r *http.Request) {
	reports, err := h.avgRepo.GetAverageReports(r.Context())
	if err != nil {
		h.logger.Error("échec de la récupération des historiques: %v", err)
		respondWithError(w, http.StatusServiceUnavailable, "erreur lors de la récupération des historiques")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(reports)
}

func (h *ReportHandler) GetAverageReportByDeviceID(w http.ResponseWriter, r *http.Request) {
	deviceID := r.PathValue("deviceID")
	reports, err := h.avgRepo.GetAverageByDeviceID(r.Context(), deviceID)
	if err != nil {
		h.logger.Error("échec de la récupération de l'historique de la machine (%s): %v", deviceID, err)
		respondWithError(w, http.StatusServiceUnavailable, "erreur lors de la récupération des reports de "+deviceID)
		return
	}

	if reports == nil {
		respondWithError(w, http.StatusNotFound, "report introuvable")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(reports)
}
