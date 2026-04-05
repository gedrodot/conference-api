package service

import (
	"context"
	"testing"

	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSlotService_ListAvailableSlots_InvalidDate(t *testing.T) {
	mockRoomRepo := new(MockRoomRepo)
	svc := NewSlotService(mockRoomRepo, nil)

	roomID := uuid.New()
	mockRoomRepo.On("GetRoomByID", mock.Anything, roomID).Return(postgres.Room{}, nil)

	_, err := svc.ListAvailableSlots(context.Background(), roomID, "invalid-date")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid date format")
}
