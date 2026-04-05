//go:generate swag init -g cmd/app/main.go -o docs --parseDependency --parseInternal

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "conference/docs"
	"conference/internal/database"
	"conference/internal/handler"
	"conference/internal/repository"
	"conference/internal/repository/postgres"
	"conference/internal/service"
)

const jwtSecret = "your-super-secret-key-change-in-production"

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg := database.NewConfig()

	dbPool, err := database.NewDB(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbPool.Close()
	log.Println("Database connected")

	queries := postgres.New(dbPool)

	baseRepo := repository.NewBaseRepo(dbPool, queries)

	roomRepo := repository.NewRoomRepo(baseRepo)
	bookingRepo := repository.NewBookRepo(baseRepo)
	scheduleRepo := repository.NewScheduleRepo(baseRepo)
	slotRepo := repository.NewSLotRepo(baseRepo)
	userRepo := repository.NewUserRepo(baseRepo)
	log.Println("Repositories initialized")

	roomService := service.NewRoomService(roomRepo, scheduleRepo, slotRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo)
	scheduleService := service.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotService := service.NewSlotService(roomRepo, slotRepo)
	authService := service.NewAuthService(userRepo, jwtSecret)
	log.Println("Services initialized")

	h := handler.NewHandler(roomService, bookingService, scheduleService, slotService, authService)
	log.Println("Handler initialized")

	router := handler.NewRouter(h)
	log.Println("Router configured")

	addr := ":8080"

	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Server starting on %s", srv.Addr)
		serverErrors <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		log.Println("Shutting down server gracefully...")
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
