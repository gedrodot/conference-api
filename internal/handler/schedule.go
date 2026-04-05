package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"conference/internal/domain"
	"conference/internal/models"
	"conference/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// @Summary Create schedule
// @Description Create room schedule and generate slots
// @Tags Schedules
// @Accept json
// @Produce json
// @Param roomId path string true "Room ID"
// @Param data body models.CreateScheduleRequest true "Schedule request"
// @Success 200 {object} map[string]string
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Security Bearer
// @Router /admin/rooms/{roomId}/schedule/create [post]
func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomIDStr := chi.URLParam(r, "roomId")
	if roomIDStr == "" {
		HandleError(w, domain.ErrInvalidRequest.WithError(nil))
		return
	}
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	var req models.CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	createScheduleDTO := service.CreateScheduleDTO{
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	}
	if err := h.scheduleService.CreateScheduleAndGenerateSlots(ctx, createScheduleDTO); err != nil {
		HandleError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := map[string]interface{}{
		"schedule": map[string]interface{}{
			"roomId":     roomID,
			"daysOfWeek": req.DaysOfWeek,
			"startTime":  req.StartTime,
			"endTime":    req.EndTime,
		},
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}