package models

type Booking struct {
	ID             string  `json:"id"`
	SlotID         string  `json:"slotId"`
	UserID         string  `json:"userId"`
	Status         string  `json:"status"` // active, cancelled
	ConferenceLink *string `json:"conferenceLink,omitempty"`
}

type CreateBookingRequest struct {
	SlotID               string `json:"slotId" validate:"required"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type BookingListResponse struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}
