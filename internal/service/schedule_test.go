package service

import (
	"context"
	"testing"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestScheduleService_ValidationErrors(t *testing.T) {
	mockRoomRepo := new(MockRoomRepo)
	mockScheduleRepo := new(MockScheduleRepo)
	svc := NewScheduleService(mockRoomRepo, mockScheduleRepo, nil)

	roomID := uuid.New()

	mockRoomRepo.On("GetRoomByID", mock.Anything, roomID).Return(postgres.Room{ID: roomID}, nil)
	mockScheduleRepo.On("CheckScheduleExists", mock.Anything, roomID).Return(false, nil)

	tests := []struct {
		name        string
		dto         CreateScheduleDTO
		expectedErr string
	}{
		{
			name:        "Invalid Start Time Format",
			dto:         CreateScheduleDTO{RoomID: roomID, StartTime: "25:00", EndTime: "18:00"},
			expectedErr: "invalid start time format",
		},
		{
			name:        "End Time Before Start Time",
			dto:         CreateScheduleDTO{RoomID: roomID, StartTime: "18:00", EndTime: "09:00"},
			expectedErr: "end time must be after start time",
		},
		{
			name:        "Not Multiple of 30 mins",
			dto:         CreateScheduleDTO{RoomID: roomID, StartTime: "10:00", EndTime: "10:15"},
			expectedErr: "time range must be a multiple of 30 minutes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.CreateScheduleAndGenerateSlots(context.Background(), tt.dto)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.expectedErr)
		})
	}
}

func TestScheduleService_AlreadyExists(t *testing.T) {
	mockRoomRepo := new(MockRoomRepo)
	mockScheduleRepo := new(MockScheduleRepo)
	svc := NewScheduleService(mockRoomRepo, mockScheduleRepo, nil)

	roomID := uuid.New()

	mockRoomRepo.On("GetRoomByID", mock.Anything, roomID).Return(postgres.Room{ID: roomID}, nil)

	mockScheduleRepo.On("CheckScheduleExists", mock.Anything, roomID).Return(true, nil)

	dto := CreateScheduleDTO{RoomID: roomID, StartTime: "10:00", EndTime: "12:00"}
	err := svc.CreateScheduleAndGenerateSlots(context.Background(), dto)

	assert.ErrorIs(t, err, domain.ErrScheduleExists)
}

func (m *MockScheduleRepo) ListAllSchedules(ctx context.Context) ([]postgres.Schedule, error) {
	args := m.Called(ctx)
	return args.Get(0).([]postgres.Schedule), args.Error(1)
}
