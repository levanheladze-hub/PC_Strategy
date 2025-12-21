package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"strategy/internal/dto"
	"strategy/internal/service"
	"strategy/internal/utils"

	"go.uber.org/zap"
)

type StrategyHandler struct {
	svc *service.StrategyService
	log *utils.Logger
}

func NewStrategyHandler(
	svc *service.StrategyService,
	log *utils.Logger,
) *StrategyHandler {
	return &StrategyHandler{
		svc: svc,
		log: log,
	}
}

func (h *StrategyHandler) Calculate(w http.ResponseWriter, r *http.Request) {
	// UUID из header
	uuid := r.Header.Get("UUID")
	ctx := utils.WithUUID(r.Context(), uuid)

	h.log.Info("CALCULATE handler started",
		zap.String("uuid", uuid),
	)

	// Read raw body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	// DTO
	var req dto.StrategyRequestDTO
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// DTO → DOMAIN
	input := utils.StrategyInputFromDTO(req, uuid)

	// Call service
	result, err := h.svc.Calculate(ctx, input, bodyBytes)
	if err != nil {
		h.log.Error("calculation failed",
			zap.String("uuid", uuid),
			zap.Error(err),
		)
		http.Error(w, "calculation failed", http.StatusInternalServerError)
		return
	}

	// DOMAIN → DTO
	responseDTO := utils.StrategyOutputToDTO(*result)

	// Response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("UUID", result.GlobalID)

	if err := json.NewEncoder(w).Encode(responseDTO); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}

	h.log.Info("CALCULATE handler finished",
		zap.String("uuid", result.GlobalID),
		zap.String("appNumber", responseDTO.AppNumber),
		zap.Int("decisionsCount", len(responseDTO.Decisions)),
	)
}
