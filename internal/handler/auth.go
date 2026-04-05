package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"conference/internal/domain"
	"conference/internal/models"
)

// @Summary Dummy login
// @Description Generate dummy JWT token by role
// @Tags Auth
// @Accept json
// @Produce json
// @Param data body models.LoginRequest true "Login payload"
// @Success 200 {object} models.TokenResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /dummyLogin [post]
func (h *Handler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	token, err := h.authService.GenerateDummyToken(ctx, req.Role)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := models.TokenResponse{
		Token: token,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}
// @Summary Service info
// @Description Returns service metadata
// @Tags Info
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /_info [get]
func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	response := map[string]any{
		"name":        "Conference Booking API",
		"version":     "1.0.0",
		"description": "API for managing conference room bookings",
		"status":      "operational",
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}