package service

import (
	"context"
	"testing"

	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRoomService_CreateRoom_Validation(t *testing.T) {
	mockRoomRepo := new(MockRoomRepo)
	mockScheduleRepo := new(MockScheduleRepo)
	mockSlotRepo := new(MockSlotRepo)
	mockScheduleRepo.On("ListAllSchedules", mock.Anything).Return(nil, nil)
	s := NewRoomService(mockRoomRepo, mockScheduleRepo, mockSlotRepo)

	_, err := s.CreateRoom(context.Background(), CreateRoomDTO{Name: ""})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestRoomService_ListRooms(t *testing.T) {
	mockRoomRepo := new(MockRoomRepo)
	mockScheduleRepo := new(MockScheduleRepo)
	mockSlotRepo := new(MockSlotRepo)
	mockScheduleRepo.On("ListAllSchedules", mock.Anything).Return(nil, nil)
	s := NewRoomService(mockRoomRepo, mockScheduleRepo, mockSlotRepo)

	mockRoomRepo.On("ListRooms", mock.Anything).Return([]postgres.Room{{Name: "Room 1"}}, nil)

	rooms, err := s.ListRooms(context.Background())
	assert.NoError(t, err)
	assert.Len(t, rooms, 1)
}

func TestRoomService_CreateRoom_Success(t *testing.T) {
	mockRoomRepo := new(MockRoomRepo)
	mockScheduleRepo := new(MockScheduleRepo)
	mockSlotRepo := new(MockSlotRepo)
	mockScheduleRepo.On("ListAllSchedules", mock.Anything).Return(nil, nil)
	s := NewRoomService(mockRoomRepo, mockScheduleRepo, mockSlotRepo)

	desc := "Beautiful room"
	cap := int32(10)
	dto := CreateRoomDTO{
		Name:        "Conference Room",
		Description: &desc,
		Capacity:    &cap,
	}

	mockRoomRepo.On("CreateRoom", mock.Anything, mock.MatchedBy(func(p postgres.CreateRoomParams) bool {
		return p.Name == dto.Name && p.Description.String == desc && p.Capacity.Int32 == cap
	})).Return(postgres.Room{ID: uuid.New(), Name: dto.Name}, nil)

	room, err := s.CreateRoom(context.Background(), dto)

	assert.NoError(t, err)
	assert.Equal(t, dto.Name, room.Name)
	mockRoomRepo.AssertExpectations(t)
}
