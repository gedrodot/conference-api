package repository

import (
	"context"
	"errors"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SlotRepo struct {
	*BaseRepo
}

func NewSLotRepo(base *BaseRepo) *SlotRepo {
	return &SlotRepo{BaseRepo: base}
}

func (r *SlotRepo) CreateSlot(ctx context.Context, arg postgres.CreateSlotParams) (postgres.Slot, error) {
	return r.getQueries(ctx).CreateSlot(ctx, arg)
}

func (r *SlotRepo) ListAvailableSlots(ctx context.Context, arg postgres.ListAvailableSlotsParams) ([]postgres.Slot, error) {
	return r.getQueries(ctx).ListAvailableSlots(ctx, arg)
}

func (r *SlotRepo) GetSlotByID(ctx context.Context, id uuid.UUID) (postgres.Slot, error) {
	slot, err := r.getQueries(ctx).GetSlotByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Slot{}, domain.ErrSlotNotFound
		}
		return postgres.Slot{}, err
	}
	return slot, nil
}
