package repository

import (
	"context"
	"errors"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type BookRepo struct {
	*BaseRepo
}

func NewBookRepo(base *BaseRepo) *BookRepo {
	return &BookRepo{BaseRepo: base}
}

func (r *BookRepo) CreateBooking(ctx context.Context, arg postgres.CreateBookingParams) (postgres.Booking, error) {
	booking, err := r.getQueries(ctx).CreateBooking(ctx, arg)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return postgres.Booking{}, domain.ErrSlotAlreadyBooked
		}
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return postgres.Booking{}, domain.ErrSlotNotFound
		}
		return postgres.Booking{}, err
	}
	return booking, nil
}

func (r *BookRepo) GetBookingByID(ctx context.Context, id uuid.UUID) (postgres.Booking, error) {
	booking, err := r.getQueries(ctx).GetBookingByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Booking{}, domain.ErrBookingNotFound
		}
		return postgres.Booking{}, err
	}
	return booking, nil
}

func (r *BookRepo) CancelBooking(ctx context.Context, arg postgres.CancelBookingParams) (postgres.Booking, error) {
	booking, err := r.getQueries(ctx).CancelBooking(ctx, arg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.Booking{}, domain.ErrBookingNotFound
		}
		return postgres.Booking{}, err
	}
	return booking, nil
}

func (r *BookRepo) ListBookings(ctx context.Context, arg postgres.ListBookingsParams) ([]postgres.Booking, error) {
	return r.getQueries(ctx).ListBookings(ctx, arg)
}

func (r *BookRepo) CountBookings(ctx context.Context) (int64, error) {
	return r.getQueries(ctx).CountBookings(ctx)
}

func (r *BookRepo) ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]postgres.Booking, error) {
	return r.getQueries(ctx).ListUserFutureBookings(ctx, userID)
}
