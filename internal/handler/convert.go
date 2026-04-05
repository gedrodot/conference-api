package handler

import (
	"conference/internal/models"
	"conference/internal/repository/postgres"
)

func bookingModelFromDB(b postgres.Booking) models.Booking {
	booking := models.Booking{
		ID:             b.ID.String(),
		SlotID:         b.SlotID.String(),
		UserID:         b.UserID.String(),
		Status:         string(b.Status),
		ConferenceLink: nil,
	}

	if b.ConferenceLink.Valid {
		booking.ConferenceLink = &b.ConferenceLink.String
	}

	return booking
}

func bookingModelsFromDB(bookings []postgres.Booking) []models.Booking {
	result := make([]models.Booking, 0, len(bookings))
	for _, booking := range bookings {
		result = append(result, bookingModelFromDB(booking))
	}
	return result
}

func bookingListResponse(bookings []postgres.Booking, page, pageSize int, total int64) models.BookingListResponse {
	return models.BookingListResponse{
		Bookings: bookingModelsFromDB(bookings),
		Pagination: models.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    int(total),
		},
	}
}

func roomModelFromDB(r postgres.Room) models.Room {
	room := models.Room{
		ID:          r.ID.String(),
		Name:        r.Name,
		Description: nil,
		Capacity:    nil,
	}

	if r.Description.Valid {
		room.Description = &r.Description.String
	}
	if r.Capacity.Valid {
		capacity := int(r.Capacity.Int32)
		room.Capacity = &capacity
	}
	if r.CreatedAt.Valid {
		room.CreatedAt = &r.CreatedAt.Time
	}

	return room
}

func roomModelsFromDB(rooms []postgres.Room) []models.Room {
	result := make([]models.Room, 0, len(rooms))
	for _, room := range rooms {
		result = append(result, roomModelFromDB(room))
	}
	return result
}

func slotModelFromDB(s postgres.Slot) models.Slot {
	return models.Slot{
		ID:        s.ID.String(),
		RoomID:    s.RoomID.String(),
		StartTime: s.StartTime.Time,
		EndTime:   s.EndTime.Time,
	}
}

func slotModelsFromDB(slots []postgres.Slot) []models.Slot {
	result := make([]models.Slot, 0, len(slots))
	for _, slot := range slots {
		result = append(result, slotModelFromDB(slot))
	}
	return result
}
