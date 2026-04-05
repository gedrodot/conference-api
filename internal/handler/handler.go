package handler

import (
	"conference/internal/service"
)

type Handler struct {
	roomService     *service.RoomService
	bookingService  *service.BookingService
	scheduleService *service.ScheduleService
	slotService     *service.SlotService
	authService     *service.AuthService
}

func NewHandler(
	rs *service.RoomService,
	bs *service.BookingService,
	ss *service.ScheduleService,
	sls *service.SlotService,
	us *service.AuthService,
) *Handler {
	return &Handler{
		roomService:     rs,
		bookingService:  bs,
		scheduleService: ss,
		slotService:     sls,
		authService:     us,
	}
}