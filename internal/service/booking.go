package service

import (
	"context"
	"fmt"
	"time"

	"conference/internal/domain"
	"conference/internal/repository/postgres"

	"github.com/google/uuid"
)

type BookingService struct {
	bookingRepo BookRepo
	slotRepo    SlotRepo
}

func NewBookingService(b BookRepo, s SlotRepo) *BookingService {
	return &BookingService{bookingRepo: b, slotRepo: s}
}

type CreateBookingDTO struct {
	UserID               uuid.UUID
	SlotID               uuid.UUID
	CreateConferenceLink bool
}

func (s *BookingService) CreateBooking(ctx context.Context, dto CreateBookingDTO) (postgres.Booking, error) {
	slot, err := s.slotRepo.GetSlotByID(ctx, dto.SlotID)
	if err != nil {
		return postgres.Booking{}, err
	}

	if slot.StartTime.Time.Before(time.Now().UTC()) {
		return postgres.Booking{}, domain.ErrInvalidRequest.WithError(fmt.Errorf("cannot book a slot in the past"))
	}

	var confLink *string
	if dto.CreateConferenceLink {
		link := fmt.Sprintf("https://meet.dummy.com/%s", uuid.New().String())
		confLink = &link
	}

	params := postgres.CreateBookingParams{
		SlotID: dto.SlotID,
		UserID: dto.UserID,
	}
	if confLink != nil {
		params.ConferenceLink.String = *confLink
		params.ConferenceLink.Valid = true
	}

	return s.bookingRepo.CreateBooking(ctx, params)
}

func (s *BookingService) CancelBooking(ctx context.Context, bookingID, userID uuid.UUID) (postgres.Booking, error) {
	booking, err := s.bookingRepo.GetBookingByID(ctx, bookingID)
	if err != nil {
		return postgres.Booking{}, err
	}

	if booking.UserID != userID {
		return postgres.Booking{}, domain.ErrForbidden
	}

	if booking.Status == postgres.BookingStatusCancelled {
		return booking, nil
	}

	params := postgres.CancelBookingParams{
		ID:     bookingID,
		UserID: userID,
	}
	return s.bookingRepo.CancelBooking(ctx, params)
}

func (s *BookingService) ListBookings(ctx context.Context, page, pageSize int) ([]postgres.Booking, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	params := postgres.ListBookingsParams{
		Limit:  int32(pageSize),
		Offset: int32(offset),
	}

	bookings, err := s.bookingRepo.ListBookings(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.bookingRepo.CountBookings(ctx)
	if err != nil {
		return nil, 0, err
	}

	return bookings, total, nil
}

func (s *BookingService) ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]postgres.Booking, error) {
	return s.bookingRepo.ListUserFutureBookings(ctx, userID)
}
