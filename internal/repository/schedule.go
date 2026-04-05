package repository

import (
	"context"
	"errors"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type ScheduleRepo struct {
	*BaseRepo
}

func NewScheduleRepo(base *BaseRepo) *ScheduleRepo {
	return &ScheduleRepo{BaseRepo: base}
}

func (r *ScheduleRepo) CheckScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	return r.getQueries(ctx).CheckScheduleExists(ctx, roomID)
}

func (r *ScheduleRepo) CreateSchedule(ctx context.Context, arg postgres.CreateScheduleParams) (postgres.Schedule, error) {
	schedule, err := r.getQueries(ctx).CreateSchedule(ctx, arg)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { //UNIQUE INDEX
			return postgres.Schedule{}, domain.ErrScheduleExists
		}
		return postgres.Schedule{}, err
	}
	return schedule, nil
}

func (r *ScheduleRepo) ListAllSchedules(ctx context.Context) ([]postgres.Schedule, error) {
	return r.getQueries(ctx).ListAllSchedules(ctx)
}
