package repository

import (
	"context"
	"errors"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type RoomRepo struct {
	*BaseRepo
}

func NewRoomRepo(base *BaseRepo) *RoomRepo {
	return &RoomRepo{BaseRepo: base}
}

func (r *RoomRepo) CreateRoom(ctx context.Context, arg postgres.CreateRoomParams) (postgres.Room, error) {
	return r.getQueries(ctx).CreateRoom(ctx, arg)
}

func (r *RoomRepo) ListRooms(ctx context.Context) ([]postgres.Room, error) {
	return r.getQueries(ctx).ListRooms(ctx)
}

func (r *RoomRepo) GetRoomByID(ctx context.Context, id uuid.UUID) (postgres.Room, error) {
	room, err := r.getQueries(ctx).GetRoomByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Room{}, domain.ErrRoomNotFound
		}
		return postgres.Room{}, err
	}
	return room, nil
}
