package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestBookingService_CreateBooking(t *testing.T) {
	now := time.Now().UTC()
	slotID := uuid.New()
	userID := uuid.New()
	bookingID := uuid.New()

	tests := []struct {
		name                 string
		dto                  CreateBookingDTO
		slotResponse         postgres.Slot
		slotErr              error
		createBookingMatcher func(arg postgres.CreateBookingParams) bool
		createBookingResp    postgres.Booking
		createBookingErr     error
		wantErr              error
	}{
		{
			name:         "success without conference link",
			dto:          CreateBookingDTO{UserID: userID, SlotID: slotID, CreateConferenceLink: false},
			slotResponse: postgres.Slot{ID: slotID, StartTime: pgtype.Timestamptz{Time: now.Add(24 * time.Hour), Valid: true}},
			createBookingMatcher: func(arg postgres.CreateBookingParams) bool {
				return arg.SlotID == slotID && arg.UserID == userID && !arg.ConferenceLink.Valid
			},
			createBookingResp: postgres.Booking{ID: bookingID, SlotID: slotID, UserID: userID},
		},
		{
			name:         "success with conference link",
			dto:          CreateBookingDTO{UserID: userID, SlotID: slotID, CreateConferenceLink: true},
			slotResponse: postgres.Slot{ID: slotID, StartTime: pgtype.Timestamptz{Time: now.Add(24 * time.Hour), Valid: true}},
			createBookingMatcher: func(arg postgres.CreateBookingParams) bool {
				return arg.SlotID == slotID && arg.UserID == userID && arg.ConferenceLink.Valid && strings.HasPrefix(arg.ConferenceLink.String, "https://meet.dummy.com/")
			},
			createBookingResp: postgres.Booking{ID: bookingID, SlotID: slotID, UserID: userID, ConferenceLink: pgtype.Text{String: "https://meet.dummy.com/test", Valid: true}},
		},
		{
			name:    "slot repo error",
			dto:     CreateBookingDTO{UserID: userID, SlotID: slotID},
			slotErr: domain.ErrSlotNotFound,
			wantErr: domain.ErrSlotNotFound,
		},
		{
			name:         "slot in the past",
			dto:          CreateBookingDTO{UserID: userID, SlotID: slotID},
			slotResponse: postgres.Slot{ID: slotID, StartTime: pgtype.Timestamptz{Time: now.Add(-24 * time.Hour), Valid: true}},
			wantErr:      domain.ErrInvalidRequest,
		},
		{
			name:         "booking repo error",
			dto:          CreateBookingDTO{UserID: userID, SlotID: slotID},
			slotResponse: postgres.Slot{ID: slotID, StartTime: pgtype.Timestamptz{Time: now.Add(24 * time.Hour), Valid: true}},
			createBookingMatcher: func(arg postgres.CreateBookingParams) bool {
				return arg.SlotID == slotID && arg.UserID == userID
			},
			createBookingErr: errors.New("db failure"),
			wantErr:          errors.New("db failure"),
		},
	}

	for _, tc := range tests {
		c := tc
		t.Run(tc.name, func(t *testing.T) {
			mockBookingRepo := new(MockBookingRepo)
			mockSlotRepo := new(MockSlotRepo)
			svc := NewBookingService(mockBookingRepo, mockSlotRepo)

			mockSlotRepo.On("GetSlotByID", mock.Anything, c.dto.SlotID).Return(c.slotResponse, c.slotErr)

			if c.createBookingMatcher != nil {
				mockBookingRepo.On("CreateBooking", mock.Anything, mock.MatchedBy(c.createBookingMatcher)).Return(c.createBookingResp, c.createBookingErr)
			}

			booking, err := svc.CreateBooking(context.Background(), c.dto)

			if c.wantErr != nil {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), c.wantErr.Error())
				mockBookingRepo.AssertNotCalled(t, "CreateBooking")
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, c.createBookingResp, booking)
			mockBookingRepo.AssertExpectations(t)
			mockSlotRepo.AssertExpectations(t)
		})
	}
}

func TestBookingService_CancelBooking(t *testing.T) {
	bookingID := uuid.New()
	ownerID := uuid.New()
	otherID := uuid.New()

	tests := []struct {
		name         string
		booking      postgres.Booking
		getErr       error
		cancelResp   postgres.Booking
		cancelErr    error
		requestUser  uuid.UUID
		wantErr      error
		wantBooking  postgres.Booking
		expectCancel bool
	}{
		{
			name:         "success cancel",
			booking:      postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusActive},
			cancelResp:   postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusCancelled},
			requestUser:  ownerID,
			wantBooking:  postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusCancelled},
			expectCancel: true,
		},
		{
			name:         "forbidden user",
			booking:      postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusActive},
			requestUser:  otherID,
			wantErr:      domain.ErrForbidden,
			expectCancel: false,
		},
		{
			name:         "already cancelled",
			booking:      postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusCancelled},
			requestUser:  ownerID,
			wantBooking:  postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusCancelled},
			expectCancel: false,
		},
		{
			name:         "get booking error",
			getErr:       domain.ErrBookingNotFound,
			requestUser:  ownerID,
			wantErr:      domain.ErrBookingNotFound,
			expectCancel: false,
		},
		{
			name:         "cancel booking error",
			booking:      postgres.Booking{ID: bookingID, UserID: ownerID, Status: postgres.BookingStatusActive},
			cancelErr:    errors.New("cancel failed"),
			requestUser:  ownerID,
			wantErr:      errors.New("cancel failed"),
			expectCancel: true,
		},
	}

	for _, tc := range tests {
		c := tc
		t.Run(tc.name, func(t *testing.T) {
			mockBookingRepo := new(MockBookingRepo)
			svc := NewBookingService(mockBookingRepo, nil)

			mockBookingRepo.On("GetBookingByID", mock.Anything, bookingID).Return(c.booking, c.getErr)
			if c.expectCancel {
				mockBookingRepo.On("CancelBooking", mock.Anything, mock.MatchedBy(func(arg postgres.CancelBookingParams) bool {
					return arg.ID == bookingID && arg.UserID == c.requestUser
				})).Return(c.cancelResp, c.cancelErr)
			}

			result, err := svc.CancelBooking(context.Background(), bookingID, c.requestUser)

			if c.wantErr != nil {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), c.wantErr.Error())
				if !c.expectCancel {
					mockBookingRepo.AssertNotCalled(t, "CancelBooking", mock.Anything, mock.Anything)
				}
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, c.wantBooking, result)
			mockBookingRepo.AssertExpectations(t)
		})
	}
}

func TestBookingService_ListBookings(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		listErr    error
		countErr   error
		wantErr    error
		wantLimit  int32
		wantOffset int32
	}{
		{
			name:       "valid pagination",
			page:       3,
			pageSize:   10,
			wantLimit:  10,
			wantOffset: 20,
		},
		{
			name:       "default pagination when invalid",
			page:       0,
			pageSize:   200,
			wantLimit:  20,
			wantOffset: 0,
		},
		{
			name:       "list error",
			page:       1,
			pageSize:   20,
			listErr:    errors.New("list failed"),
			wantErr:    errors.New("list failed"),
			wantLimit:  20,
			wantOffset: 0,
		},
		{
			name:       "count error",
			page:       1,
			pageSize:   20,
			countErr:   errors.New("count failed"),
			wantErr:    errors.New("count failed"),
			wantLimit:  20,
			wantOffset: 0,
		},
	}

	for _, tc := range tests {
		c := tc
		t.Run(tc.name, func(t *testing.T) {
			mockBookingRepo := new(MockBookingRepo)
			svc := NewBookingService(mockBookingRepo, nil)

			mockBookingRepo.On("ListBookings", mock.Anything, mock.MatchedBy(func(arg postgres.ListBookingsParams) bool {
				return arg.Limit == c.wantLimit && arg.Offset == c.wantOffset
			})).Return([]postgres.Booking{{ID: uuid.New()}}, c.listErr)

			if c.listErr == nil {
				mockBookingRepo.On("CountBookings", mock.Anything).Return(int64(1), c.countErr)
			}

			bookings, total, err := svc.ListBookings(context.Background(), c.page, c.pageSize)

			if c.wantErr != nil {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), c.wantErr.Error())
				return
			}

			assert.NoError(t, err)
			assert.Len(t, bookings, 1)
			assert.Equal(t, int64(1), total)
			mockBookingRepo.AssertExpectations(t)
		})
	}
}

func TestBookingService_ListUserFutureBookings(t *testing.T) {
	userID := uuid.New()
	mockBookingRepo := new(MockBookingRepo)
	svc := NewBookingService(mockBookingRepo, nil)

	mockBookingRepo.On("ListUserFutureBookings", mock.Anything, userID).Return([]postgres.Booking{{ID: uuid.New()}}, nil)

	bookings, err := svc.ListUserFutureBookings(context.Background(), userID)

	assert.NoError(t, err)
	assert.Len(t, bookings, 1)
	mockBookingRepo.AssertExpectations(t)
}
