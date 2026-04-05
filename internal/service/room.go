package service

import (
	"context"
	"fmt"

	"conference/internal/domain"
	"conference/internal/repository/postgres"
)

type RoomService struct {
	roomRepo RoomRepo
}

func NewRoomService(rr RoomRepo, sr ScheduleRepo, slr SlotRepo) *RoomService {
	return &RoomService{roomRepo: rr}
}

type CreateRoomDTO struct {
	Name        string
	Description *string
	Capacity    *int32
}

func (s *RoomService) CreateRoom(ctx context.Context, dto CreateRoomDTO) (postgres.Room, error) {
	if dto.Name == "" {
		return postgres.Room{}, domain.ErrInvalidRequest.WithError(fmt.Errorf("room name cannot be empty"))
	}
	params := postgres.CreateRoomParams{Name: dto.Name}
	if dto.Description != nil {
		params.Description.String, params.Description.Valid = *dto.Description, true
	}
	if dto.Capacity != nil {
		params.Capacity.Int32, params.Capacity.Valid = *dto.Capacity, true
	}
	return s.roomRepo.CreateRoom(ctx, params)
}

func (s *RoomService) ListRooms(ctx context.Context) ([]postgres.Room, error) {
	return s.roomRepo.ListRooms(ctx)
}
