package service

import (
	"context"
	"fmt"
	"time"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type SlotService struct {
	roomRepo RoomRepo
	slotRepo SlotRepo
}

func NewSlotService(rr RoomRepo, slr SlotRepo) *SlotService {
	return &SlotService{roomRepo: rr, slotRepo: slr}
}

func (s *SlotService) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dateStr string) ([]postgres.Slot, error) {
	if _, err := s.roomRepo.GetRoomByID(ctx, roomID); err != nil {
		return nil, err
	}

	targetDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, domain.ErrInvalidRequest.WithError(fmt.Errorf("invalid date format: %w", err))
	}

	startOfDay := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	now := time.Now().UTC()
	if startOfDay.Before(now) && endOfDay.After(now) {
		startOfDay = now
	}

	params := postgres.ListAvailableSlotsParams{
		RoomID: roomID,
		StartTime: pgtype.Timestamptz{
			Time:  startOfDay,
			Valid: true,
		},
		StartTime_2: pgtype.Timestamptz{
			Time:  endOfDay,
			Valid: true,
		},
	}

	return s.slotRepo.ListAvailableSlots(ctx, params)
}
