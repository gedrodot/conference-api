package service

import (
	"conference/internal/repository/postgres"
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// --- Mock Booking Repository ---
type MockBookingRepo struct{ mock.Mock }

func (m *MockBookingRepo) GetBookingByID(ctx context.Context, id uuid.UUID) (postgres.Booking, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(postgres.Booking), args.Error(1)
}
func (m *MockBookingRepo) CreateBooking(ctx context.Context, arg postgres.CreateBookingParams) (postgres.Booking, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(postgres.Booking), args.Error(1)
}
func (m *MockBookingRepo) CancelBooking(ctx context.Context, arg postgres.CancelBookingParams) (postgres.Booking, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(postgres.Booking), args.Error(1)
}
func (m *MockBookingRepo) ListBookings(ctx context.Context, arg postgres.ListBookingsParams) ([]postgres.Booking, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).([]postgres.Booking), args.Error(1)
}

func (m *MockBookingRepo) CountBookings(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockBookingRepo) ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]postgres.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]postgres.Booking), args.Error(1)
}

// --- Mock Slot Repository ---
type MockSlotRepo struct{ mock.Mock }

func (m *MockSlotRepo) GetSlotByID(ctx context.Context, id uuid.UUID) (postgres.Slot, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(postgres.Slot), args.Error(1)
}
func (m *MockSlotRepo) CreateSlot(ctx context.Context, arg postgres.CreateSlotParams) (postgres.Slot, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(postgres.Slot), args.Error(1)
}
func (m *MockSlotRepo) ListAvailableSlots(ctx context.Context, arg postgres.ListAvailableSlotsParams) ([]postgres.Slot, error) {
	return nil, nil
}

// --- Mock Room Repository ---
type MockRoomRepo struct{ mock.Mock }

func (m *MockRoomRepo) CreateRoom(ctx context.Context, arg postgres.CreateRoomParams) (postgres.Room, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(postgres.Room), args.Error(1)
}

func (m *MockRoomRepo) GetRoomByID(ctx context.Context, id uuid.UUID) (postgres.Room, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(postgres.Room), args.Error(1)
}

func (m *MockRoomRepo) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
func (m *MockRoomRepo) ListRooms(ctx context.Context) ([]postgres.Room, error) {
	args := m.Called(ctx)
	return args.Get(0).([]postgres.Room), args.Error(1)
}

// --- Mock Schedule Repository ---
type MockScheduleRepo struct{ mock.Mock }

func (m *MockScheduleRepo) CheckScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	args := m.Called(ctx, roomID)
	return args.Bool(0), args.Error(1)
}
func (m *MockScheduleRepo) CreateSchedule(ctx context.Context, arg postgres.CreateScheduleParams) (postgres.Schedule, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(postgres.Schedule), args.Error(1)
}

type MockUserRepo struct{ mock.Mock }

func (m *MockUserRepo) GetUserByRole(ctx context.Context, role postgres.UserRole) (postgres.GetUserByRoleRow, error) {
	args := m.Called(ctx, role)
	return args.Get(0).(postgres.GetUserByRoleRow), args.Error(1)
}
