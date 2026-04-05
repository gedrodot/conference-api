package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"conference/internal/database"
	"conference/internal/models"
	"conference/internal/repository"
	"conference/internal/repository/postgres"
	"conference/internal/service"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupIntegrationServer(t *testing.T) (*httptest.Server, func()) {
	t.Helper()

	envPath := filepath.Join("..", "..", ".env")
	err := godotenv.Load(envPath)
	require.NoError(t, err, "failed to load .env from project root")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	cfg := database.NewConfig()
	dbPool, err := database.NewDB(ctx, cfg)
	require.NoError(t, err)

	queries := postgres.New(dbPool)
	baseRepo := repository.NewBaseRepo(dbPool, queries)

	roomRepo := repository.NewRoomRepo(baseRepo)
	bookingRepo := repository.NewBookRepo(baseRepo)
	scheduleRepo := repository.NewScheduleRepo(baseRepo)
	slotRepo := repository.NewSLotRepo(baseRepo)
	userRepo := repository.NewUserRepo(baseRepo)

	roomService := service.NewRoomService(roomRepo, scheduleRepo, slotRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo)
	scheduleService := service.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotService := service.NewSlotService(roomRepo, slotRepo)
	authService := service.NewAuthService(userRepo, "your-super-secret-key-change-in-production")

	h := NewHandler(roomService, bookingService, scheduleService, slotService, authService)
	router := NewRouter(h)

	server := httptest.NewServer(router)

	cleanup := func() {
		dbPool.Close()
		server.Close()
	}

	return server, cleanup
}

func TestIntegration_BookingFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	server, cleanup := setupIntegrationServer(t)
	defer cleanup()

	client := server.Client()
	baseURL := server.URL

	adminToken := getToken(t, client, baseURL, "admin", http.StatusOK)
	userToken := getToken(t, client, baseURL, "user", http.StatusOK)

	roomID := createRoom(t, client, baseURL, adminToken, http.StatusCreated)

	targetDate := time.Now().UTC().AddDate(0, 0, 1)
	///!!!!!!!!!!!!!!!!!!!!!
	targetDate = time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 12, 0, 0, 0, time.UTC)
	weekday := int(targetDate.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	createSchedulePayload := map[string]any{
		"daysOfWeek": []int{weekday},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}

	scheduleURL := fmt.Sprintf("%s/admin/rooms/%s/schedule/create", baseURL, roomID)
	scheduleBody, err := json.Marshal(createSchedulePayload)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, scheduleURL, bytes.NewReader(scheduleBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	slotsURL := fmt.Sprintf("%s/rooms/%s/slots?date=%s", baseURL, roomID, targetDate.Format("2006-01-02"))
	slotReq, err := http.NewRequest(http.MethodGet, slotsURL, nil)
	require.NoError(t, err)
	slotReq.Header.Set("Authorization", "Bearer "+userToken)

	slotResp, err := client.Do(slotReq)
	require.NoError(t, err)
	defer slotResp.Body.Close()
	assert.Equal(t, http.StatusOK, slotResp.StatusCode)

	var slotsData struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	err = json.NewDecoder(slotResp.Body).Decode(&slotsData)
	require.NoError(t, err)
	require.NotEmpty(t, slotsData.Slots, "should return at least one available slot")

	slotID := slotsData.Slots[0].ID

	bookingPayload := map[string]any{
		"slotId":               slotID,
		"createConferenceLink": false,
	}
	bookingURL := fmt.Sprintf("%s/bookings/create", baseURL)
	bookingBody, err := json.Marshal(bookingPayload)
	require.NoError(t, err)

	bookingReq, err := http.NewRequest(http.MethodPost, bookingURL, bytes.NewReader(bookingBody))
	require.NoError(t, err)
	bookingReq.Header.Set("Content-Type", "application/json")
	bookingReq.Header.Set("Authorization", "Bearer "+userToken)

	bookingResp, err := client.Do(bookingReq)
	require.NoError(t, err)
	defer bookingResp.Body.Close()
	assert.Equal(t, http.StatusCreated, bookingResp.StatusCode)

	var bookingRespData struct {
		Booking models.Booking `json:"booking"`
	}
	err = json.NewDecoder(bookingResp.Body).Decode(&bookingRespData)
	require.NoError(t, err)
	bookingResp.Body.Close()
	bookingID := bookingRespData.Booking.ID
	require.NotEmpty(t, bookingRespData.Booking.ID, "Booking ID is empty in response")

	cancelURL := fmt.Sprintf("%s/bookings/%s/cancel", baseURL, bookingID)
	cancelReq, _ := http.NewRequest(http.MethodPost, cancelURL, nil)
	cancelReq.Header.Set("Authorization", "Bearer "+userToken)

	cancelResp, err := client.Do(cancelReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, cancelResp.StatusCode)

	cancelResp2, err := client.Do(cancelReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, cancelResp2.StatusCode)
}

func getToken(t *testing.T, client *http.Client, baseURL, role string, wantStatus int) string {
	t.Helper()

	payload := map[string]string{"role": role}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	resp, err := client.Post(baseURL+"/dummyLogin", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, wantStatus, resp.StatusCode)

	var tokenResp struct {
		Token string `json:"token"`
	}
	err = json.NewDecoder(resp.Body).Decode(&tokenResp)
	require.NoError(t, err)
	require.NotEmpty(t, tokenResp.Token)

	return tokenResp.Token
}

func createRoom(t *testing.T, client *http.Client, baseURL, token string, wantStatus int) string {
	t.Helper()

	payload := map[string]any{
		"name": "Integration Room",
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, baseURL+"/admin/rooms/create", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, wantStatus, resp.StatusCode)

	var result struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	require.NotEmpty(t, result.Room.ID)

	return result.Room.ID
}
