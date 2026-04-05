package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"conference/internal/domain"
	"conference/internal/models"
)

func HandleError(w http.ResponseWriter, err error) {
	var appErr *domain.AppError

	if errors.As(err, &appErr) {

		if appErr.Err != nil || appErr.HTTPStatus >= 500 {
			log.Printf("[ERROR] %s: %v\n", appErr.Code, appErr.Err)
		}

		WriteJSONError(w, appErr.HTTPStatus, appErr.Code, appErr.Message)
		return
	}

	log.Printf("[UNHANDLED ERROR] %+v\n", err)

	WriteJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
}

func WriteJSONError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := models.ErrorResponse{
		Error: models.ErrorDetail{
			Code:    code,
			Message: message,
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("[ERROR] failed to write json error response: %v\n", err)
	}
}
