package service

import (
	"conference/internal/repository/postgres"
	"context"

	"github.com/google/uuid"
)

type BookRepo interface {
	CreateBooking(ctx context.Context, arg postgres.CreateBookingParams) (postgres.Booking, error)
	GetBookingByID(ctx context.Context, id uuid.UUID) (postgres.Booking, error)
	CancelBooking(ctx context.Context, arg postgres.CancelBookingParams) (postgres.Booking, error)
	ListBookings(ctx context.Context, arg postgres.ListBookingsParams) ([]postgres.Booking, error)
	CountBookings(ctx context.Context) (int64, error)
	ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]postgres.Booking, error)
}
type RoomRepo interface {
	CreateRoom(ctx context.Context, arg postgres.CreateRoomParams) (postgres.Room, error)
	ListRooms(ctx context.Context) ([]postgres.Room, error)
	GetRoomByID(ctx context.Context, id uuid.UUID) (postgres.Room, error)
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type ScheduleRepo interface {
	CheckScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error)
	CreateSchedule(ctx context.Context, arg postgres.CreateScheduleParams) (postgres.Schedule, error)
	ListAllSchedules(ctx context.Context) ([]postgres.Schedule, error)
}
type SlotRepo interface {
	CreateSlot(ctx context.Context, arg postgres.CreateSlotParams) (postgres.Slot, error)
	ListAvailableSlots(ctx context.Context, arg postgres.ListAvailableSlotsParams) ([]postgres.Slot, error)
	GetSlotByID(ctx context.Context, id uuid.UUID) (postgres.Slot, error)
}

type UserRepo interface {
	GetUserByRole(ctx context.Context, role postgres.UserRole) (postgres.GetUserByRoleRow, error)
}
