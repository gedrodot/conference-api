package repository

import (
	"context"
	"errors"
	"testing"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockQuerier struct {
	mock.Mock
}
func (m *MockQuerier) CreateRoom(ctx context.Context, arg postgres.CreateRoomParams) (postgres.Room, error) {
	args := m.Called(ctx, arg)
	return args.Get(0).(postgres.Room), args.Error(1)
}
func (m *MockQuerier) ListRooms(ctx context.Context) ([]postgres.Room, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]postgres.Room), args.Error(1)
}
func (m *MockQuerier) GetRoomByID(ctx context.Context, id uuid.UUID) (postgres.Room, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(postgres.Room), args.Error(1)
}
func (m *MockQuerier) CancelBooking(ctx context.Context, arg postgres.CancelBookingParams) (postgres.Booking, error) {
	return postgres.Booking{}, nil
}
func (m *MockQuerier) CheckScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	return false, nil
}
func (m *MockQuerier) CountBookings(ctx context.Context) (int64, error) {
	return 0, nil
}
func (m *MockQuerier) CreateBooking(ctx context.Context, arg postgres.CreateBookingParams) (postgres.Booking, error) {
	return postgres.Booking{}, nil
}
func (m *MockQuerier) CreateSchedule(ctx context.Context, arg postgres.CreateScheduleParams) (postgres.Schedule, error) {
	return postgres.Schedule{}, nil
}
func (m *MockQuerier) CreateSlot(ctx context.Context, arg postgres.CreateSlotParams) (postgres.Slot, error) {
	return postgres.Slot{}, nil
}
func (m *MockQuerier) GetBookingByID(ctx context.Context, id uuid.UUID) (postgres.Booking, error) {
	return postgres.Booking{}, nil
}
func (m *MockQuerier) GetSlotByID(ctx context.Context, id uuid.UUID) (postgres.Slot, error) {
	return postgres.Slot{}, nil
}
func (m *MockQuerier) GetUserByRole(ctx context.Context, role postgres.UserRole) (postgres.GetUserByRoleRow, error) {
	return postgres.GetUserByRoleRow{}, nil
}
func (m *MockQuerier) ListAllSchedules(ctx context.Context) ([]postgres.Schedule, error) {
	return nil, nil
}
func (m *MockQuerier) ListAvailableSlots(ctx context.Context, arg postgres.ListAvailableSlotsParams) ([]postgres.Slot, error) {
	return nil, nil
}
func (m *MockQuerier) ListBookings(ctx context.Context, arg postgres.ListBookingsParams) ([]postgres.Booking, error) {
	return nil, nil
}
func (m *MockQuerier) ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]postgres.Booking, error) {
	return nil, nil
}
func TestRoomRepo_CreateRoom_Success(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	roomID := uuid.New()
	createdAt := pgtype.Timestamptz{Valid: true}
	description := pgtype.Text{String: "Test Room", Valid: true}
	capacity := pgtype.Int4{Int32: 10, Valid: true}
	expectedRoom := postgres.Room{
		ID:          roomID,
		Name:        "Test Room",
		Description: description,
		Capacity:    capacity,
		CreatedAt:   createdAt,
	}
	params := postgres.CreateRoomParams{
		Name:        "Test Room",
		Description: description,
		Capacity:    capacity,
	}
	mockQuerier.On("CreateRoom", ctx, params).Return(expectedRoom, nil)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.CreateRoom(ctx, params)
	assert.NoError(t, err)
	assert.Equal(t, expectedRoom, result)
	assert.Equal(t, roomID, result.ID)
	assert.Equal(t, "Test Room", result.Name)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_CreateRoom_DatabaseError(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	description := pgtype.Text{String: "Test Room", Valid: true}
	capacity := pgtype.Int4{Int32: 10, Valid: true}
	params := postgres.CreateRoomParams{
		Name:        "Test Room",
		Description: description,
		Capacity:    capacity,
	}
	dbError := errors.New("database connection error")
	mockQuerier.On("CreateRoom", ctx, params).Return(postgres.Room{}, dbError)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.CreateRoom(ctx, params)
	assert.Error(t, err)
	assert.Equal(t, dbError, err)
	assert.Equal(t, uuid.UUID{}, result.ID)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_ListRooms_Success(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	createdAt := pgtype.Timestamptz{Valid: true}
	expectedRooms := []postgres.Room{
		{
			ID:        uuid.New(),
			Name:      "Room 1",
			CreatedAt: createdAt,
		},
		{
			ID:        uuid.New(),
			Name:      "Room 2",
			CreatedAt: createdAt,
		},
	}
	mockQuerier.On("ListRooms", ctx).Return(expectedRooms, nil)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.ListRooms(ctx)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, expectedRooms, result)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_ListRooms_EmptyList(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	expectedRooms := []postgres.Room{}
	mockQuerier.On("ListRooms", ctx).Return(expectedRooms, nil)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.ListRooms(ctx)
	assert.NoError(t, err)
	assert.Len(t, result, 0)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_ListRooms_DatabaseError(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	dbError := errors.New("database query error")
	mockQuerier.On("ListRooms", ctx).Return(nil, dbError)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.ListRooms(ctx)
	assert.Error(t, err)
	assert.Equal(t, dbError, err)
	assert.Nil(t, result)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_GetRoomByID_Success(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	roomID := uuid.New()
	createdAt := pgtype.Timestamptz{Valid: true}
	expectedRoom := postgres.Room{
		ID:        roomID,
		Name:      "Test Room",
		CreatedAt: createdAt,
	}
	mockQuerier.On("GetRoomByID", ctx, roomID).Return(expectedRoom, nil)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.GetRoomByID(ctx, roomID)
	assert.NoError(t, err)
	assert.Equal(t, expectedRoom, result)
	assert.Equal(t, roomID, result.ID)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_GetRoomByID_NotFound(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	roomID := uuid.New()
	mockQuerier.On("GetRoomByID", ctx, roomID).Return(postgres.Room{}, pgx.ErrNoRows)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.GetRoomByID(ctx, roomID)
	assert.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrRoomNotFound)
	assert.Equal(t, uuid.UUID{}, result.ID)
	mockQuerier.AssertExpectations(t)
}
func TestRoomRepo_GetRoomByID_DatabaseError(t *testing.T) {
	ctx := context.Background()
	mockQuerier := new(MockQuerier)
	roomID := uuid.New()
	dbError := errors.New("unexpected database error")
	mockQuerier.On("GetRoomByID", ctx, roomID).Return(postgres.Room{}, dbError)
	baseRepo := NewBaseRepo(nil, mockQuerier)
	roomRepo := NewRoomRepo(baseRepo)
	result, err := roomRepo.GetRoomByID(ctx, roomID)
	assert.Error(t, err)
	assert.Equal(t, dbError, err)
	assert.NotEqual(t, domain.ErrRoomNotFound, err)
	assert.Equal(t, uuid.UUID{}, result.ID)
	mockQuerier.AssertExpectations(t)
}