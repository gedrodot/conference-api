package domain

import (
	"fmt"
	"net/http"
)

type AppError struct {
	HTTPStatus int
	Code       string
	Message    string
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(status int, code, msg string, err error) *AppError {
	return &AppError{
		HTTPStatus: status,
		Code:       code,
		Message:    msg,
		Err:        err,
	}
}

var (
	// 400 Bad Request
	ErrInvalidRequest = NewAppError(http.StatusBadRequest, "INVALID_REQUEST", "invalid request", nil)

	// 401 Unauthorized
	ErrUnauthorized = NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized", nil)

	// 403 Forbidden
	ErrForbidden = NewAppError(http.StatusForbidden, "FORBIDDEN", "access denied", nil)

	// 404 Not Found
	ErrNotFound        = NewAppError(http.StatusNotFound, "NOT_FOUND", "resource not found", nil)
	ErrRoomNotFound    = NewAppError(http.StatusNotFound, "ROOM_NOT_FOUND", "room not found", nil)
	ErrSlotNotFound    = NewAppError(http.StatusNotFound, "SLOT_NOT_FOUND", "slot not found", nil)
	ErrBookingNotFound = NewAppError(http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found", nil)

	// 409 Conflict
	ErrSlotAlreadyBooked = NewAppError(http.StatusConflict, "SLOT_ALREADY_BOOKED", "slot is already booked", nil)
	ErrScheduleExists    = NewAppError(http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed", nil)

	// 500 Internal Server Error
	ErrInternalError = NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error", nil)
)

func (e *AppError) WithError(err error) *AppError {
	return &AppError{
		HTTPStatus: e.HTTPStatus,
		Code:       e.Code,
		Message:    e.Message,
		Err:        err,
	}
}
