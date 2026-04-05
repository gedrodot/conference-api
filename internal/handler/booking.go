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

// @Summary Create booking
// @Description Create a new booking for the authenticated user
// @Tags Bookings
// @Accept json
// @Produce json
// @Param data body models.CreateBookingRequest true "Booking request"
// @Success 201 {object} models.Booking
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Security Bearer
// @Router /bookings/create [post]
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := GetUserID(ctx)
	if err != nil {
		HandleError(w, domain.ErrUnauthorized)
		return
	}
	var req models.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	createBookingDTO := service.CreateBookingDTO{
		UserID:               userID,
		SlotID:               slotID,
		CreateConferenceLink: req.CreateConferenceLink,
	}
	booking, err := h.bookingService.CreateBooking(ctx, createBookingDTO)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := bookingModelFromDB(booking)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	finalResponse := map[string]interface{}{
		"bookings": response,
	}
	if err := json.NewEncoder(w).Encode(finalResponse); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}
// @Summary Cancel booking
// @Description Cancel a booking belonging to the authenticated user
// @Tags Bookings
// @Produce json
// @Param bookingId path string true "Booking ID"
// @Success 200 {object} models.Booking
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Security Bearer
// @Router /bookings/{bookingId}/cancel [post]
func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := GetUserID(ctx)
	if err != nil {
		HandleError(w, domain.ErrUnauthorized)
		return
	}
	bookingIDStr := chi.URLParam(r, "bookingId")
	if bookingIDStr == "" {
		HandleError(w, domain.ErrInvalidRequest.WithError(nil))
		return
	}
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		HandleError(w, domain.ErrInvalidRequest.WithError(err))
		return
	}
	booking, err := h.bookingService.CancelBooking(ctx, bookingID, userID)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := bookingModelFromDB(booking)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	finalResponse := map[string]interface{}{
		"bookings": response,
	}
	if err := json.NewEncoder(w).Encode(finalResponse); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}
// @Summary List all bookings
// @Description Return all bookings with pagination
// @Tags Bookings
// @Produce json
// @Param page query int false "Page number"
// @Param pageSize query int false "Page size"
// @Success 200 {object} models.BookingListResponse
// @Failure 500 {object} models.ErrorResponse
// @Security Bearer
// @Router /admin/bookings [get]
func (h *Handler) ListAllBookings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page := 1
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if err := json.Unmarshal([]byte(pageStr), &page); err != nil {
			page = 1
		}
	}
	pageSize := 20
	if pageSizeStr := r.URL.Query().Get("pageSize"); pageSizeStr != "" {
		if err := json.Unmarshal([]byte(pageSizeStr), &pageSize); err != nil {
			pageSize = 20
		}
	}
	bookings, total, err := h.bookingService.ListBookings(ctx, page, pageSize)
	if err != nil {
		HandleError(w, err)
		return
	}
	response := bookingListResponse(bookings, page, pageSize, total)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}
// @Summary List my bookings
// @Description Return future bookings for authenticated user
// @Tags Bookings
// @Produce json
// @Success 200 {object} models.BookingListResponse
// @Failure 401 {object} models.ErrorResponse
// @Security Bearer
// @Router /bookings/my [get]
func (h *Handler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := GetUserID(ctx)
	if err != nil {
		HandleError(w, domain.ErrUnauthorized)
		return
	}
	bookings, err := h.bookingService.ListUserFutureBookings(ctx, userID)
	if err != nil {
		HandleError(w, err)
		return
	}
	bookingList := bookingModelsFromDB(bookings)
	response := models.BookingListResponse{
		Bookings: bookingList,
		Pagination: models.Pagination{
			Page:     1,
			PageSize: len(bookingList),
			Total:    len(bookingList),
		},
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] failed to write response: %v\n", err)
	}
}