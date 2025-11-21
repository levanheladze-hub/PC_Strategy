package handler

import (
	"encoding/json"
	"net/http"

	"strategy/internal/domain"
	"strategy/internal/service"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

type StrategyHandler struct {
	svc *service.StrategyService
	log *utils.Logger
}

func NewStrategyHandler(svc *service.StrategyService, log *utils.Logger) *StrategyHandler {
	return &StrategyHandler{svc: svc, log: log}
}

func (h *StrategyHandler) Calculate(w http.ResponseWriter, r *http.Request) {
	h.log.Info("CALCULATE handler started")

	var req domain.StrategyRequest

	h.log.Info("Reading request body")
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Error("Failed to decode JSON", zap.Error(err))
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	h.log.Info("JSON parsed successfully")

	h.log.Info("Calling StrategyService.Calculate")
	res, err := h.svc.Calculate(r.Context(), req)
	if err != nil {
		h.log.Error("Service returned error", zap.Error(err))
		http.Error(w, "calculation failed", http.StatusInternalServerError)
		return
	}

	h.log.Info("Encoding response")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)

	h.log.Info("CALCULATE handler finished")
}
