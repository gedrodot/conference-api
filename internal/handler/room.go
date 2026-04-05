package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"conference/internal/domain"
	"conference/internal/models"
	"conference/internal/service"
)

// @Summary Create room
// @Description Create a new conference room
// @Tags Rooms
// @Accept json
// @Produce json
// @Param data body models.CreateRoomRequest true "Room request"
// @Success 201 {object} models.Room
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Security Bearer
// @Router /admin/rooms/create [post]
func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req models.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	createRoomDTO := service.CreateRoomDTO{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    nil,
	}
	if req.Capacity != nil {
		capacity := int32(*req.Capacity)
		createRoomDTO.Capacity = &capacity
	}
	room, err := h.roomService.CreateRoom(ctx, createRoomDTO)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := roomModelFromDB(room)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	finalResponse := map[string]interface{}{
		"room": response,
	}
	if err := json.NewEncoder(w).Encode(finalResponse); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}
// @Summary List rooms
// @Description Return all conference rooms
// @Tags Rooms
// @Produce json
// @Success 200 {array} []models.Room
// @Failure 500 {object} models.ErrorResponse
// @Security Bearer
// @Router /rooms [get]
func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rooms, err := h.roomService.ListRooms(ctx)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := roomModelsFromDB(rooms)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	finalResponse := map[string]interface{}{
		"rooms": response,
	}
	if err := json.NewEncoder(w).Encode(finalResponse); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}