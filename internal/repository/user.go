package repository

import (
	"conference/internal/domain"
	"conference/internal/repository/postgres"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type UserRepo struct {
	*BaseRepo
}

func NewUserRepo(base *BaseRepo) *UserRepo {
	return &UserRepo{BaseRepo: base}
}

func (r *UserRepo) GetUserByRole(ctx context.Context, role postgres.UserRole) (postgres.GetUserByRoleRow, error) {
	user, err := r.getQueries(ctx).GetUserByRole(ctx, role)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return postgres.GetUserByRoleRow{}, domain.ErrNotFound
		}
		return postgres.GetUserByRoleRow{}, err
	}

	return user, nil
}
