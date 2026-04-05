package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(h *Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Post("/dummyLogin", h.DummyLogin)
	r.Get("/_info", h.Info)
	r.Group(func(r chi.Router) {
		r.Use(h.Auth)
		r.Route("/admin", func(r chi.Router) {
			r.Use(h.AdminOnly)
			r.Post("/rooms/create", h.CreateRoom)
			r.Post("/rooms/{roomId}/schedule/create", h.CreateSchedule)
			r.Get("/bookings", h.ListAllBookings)
		})
		r.Get("/rooms", h.ListRooms)
		r.Get("/rooms/{roomId}/slots", h.ListAvailableSlots)
		r.Route("/bookings", func(r chi.Router) {
			r.Use(h.UserOnly)
			r.Post("/create", h.CreateBooking)
			r.Get("/my", h.ListMyBookings)
			r.Post("/{bookingId}/cancel", h.CancelBooking)
		})
	})
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	return r
}