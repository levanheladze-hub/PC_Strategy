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

func NewStrategyHandler(svc *service.StrategyService, log *utils.Logger) *StrategyHandler {
	return &StrategyHandler{
		svc: svc,
		log: log,
	}
}

func (h *StrategyHandler) Calculate(w http.ResponseWriter, r *http.Request) {
	h.log.Info("CALCULATE handler started")

	// 1. Читаем raw JSON
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error("failed to read body", zap.Error(err))
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	// 2. Парсим DTO
	var req dto.StrategyRequestDTO
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		h.log.Error("failed to unmarshal request", zap.Error(err))
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// 3. DTO → DOMAIN
	input := utils.StrategyInputFromDTO(req)

	h.log.Info("request mapped to domain",
		zap.String("appNumber", input.Application.AppNumber),
	)

	// 4. Вызов сервиса
	result, err := h.svc.Calculate(
		r.Context(),
		input,
		bodyBytes, // 💥 оригинальный JSON
	)
	if err != nil {
		h.log.Error("calculation failed", zap.Error(err))
		http.Error(w, "calculation failed", http.StatusInternalServerError)
		return
	}

	// 5. DOMAIN → DTO
	responseDTO := utils.StrategyOutputToDTO(*result)

	// 6. Ответ
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responseDTO); err != nil {
		h.log.Error("failed to encode response", zap.Error(err))
		http.Error(w, "response encode error", http.StatusInternalServerError)
		return
	}

	h.log.Info("CALCULATE handler finished",
		zap.String("appNumber", responseDTO.AppNumber),
		zap.Int("decisionsCount", len(responseDTO.Decisions)),
	)
}
