package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"conference/internal/domain"
	_ "conference/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// @Summary List available slots
// @Description Return available slots for a room on a specific date
// @Tags Slots
// @Produce json
// @Param roomId path string true "Room ID"
// @Param date query string true "Date in YYYY-MM-DD format"
// @Success 200 {array} []models.Slot
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Security Bearer
// @Router /rooms/{roomId}/slots [get]
func (h *Handler) ListAvailableSlots(w http.ResponseWriter, r *http.Request) {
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
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		HandleError(w, domain.ErrInvalidRequest.WithError(nil))
		return
	}
	slots, err := h.slotService.ListAvailableSlots(ctx, roomID, dateStr)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := slotModelsFromDB(slots)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	finalResponse := map[string]interface{}{
		"slots": response,
	}
	if err := json.NewEncoder(w).Encode(finalResponse); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}