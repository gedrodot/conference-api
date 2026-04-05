package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"conference/internal/database"
	"conference/internal/models"
	"conference/internal/repository"
	"conference/internal/repository/postgres"
	"conference/internal/service"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2E_BookingFlow(t *testing.T) {

	_ = godotenv.Load("../../.env")
	cfg := database.NewConfig()
	db, err := database.NewDB(context.Background(), cfg)
	require.NoError(t, err)
	defer db.Close()

	queries := postgres.New(db)
	baseRepo := repository.NewBaseRepo(db, queries)

	roomRepo := repository.NewRoomRepo(baseRepo)
	bookingRepo := repository.NewBookRepo(baseRepo)
	scheduleRepo := repository.NewScheduleRepo(baseRepo)
	slotRepo := repository.NewSLotRepo(baseRepo)
	userRepo := repository.NewUserRepo(baseRepo)

	roomSvc := service.NewRoomService(roomRepo, scheduleRepo, slotRepo)
	bookingSvc := service.NewBookingService(bookingRepo, slotRepo)
	scheduleSvc := service.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotSvc := service.NewSlotService(roomRepo, slotRepo)
	authSvc := service.NewAuthService(userRepo, "test-secret")

	h := NewHandler(roomSvc, bookingSvc, scheduleSvc, slotSvc, authSvc)
	router := NewRouter(h)
	server := httptest.NewServer(router)
	defer server.Close()

	adminToken := getDummyToken(t, server, "admin")
	userToken := getDummyToken(t, server, "user")
	roomReq := map[string]interface{}{"name": "E2E Room " + uuid.New().String()}
	reqBody, _ := json.Marshal(roomReq)
	req, _ := http.NewRequest("POST", server.URL+"/admin/rooms/create", bytes.NewBuffer(reqBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := server.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var respData map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&respData)
	require.NoError(t, err)

	room, ok := respData["room"].(map[string]interface{})
	require.True(t, ok, "response should contain 'room' object")

	roomID, ok := room["id"].(string)
	require.True(t, ok, "room object should contain 'id' string")

	url := fmt.Sprintf("%s/admin/rooms/%s/schedule/create", server.URL, roomID)

	schedReq := map[string]interface{}{
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "10:00",
		"endTime":    "11:00",
	}
	body, _ := json.Marshal(schedReq)

	req, _ = http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = server.Client().Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	url = fmt.Sprintf("%s/rooms/%s/slots?date=%s", server.URL, roomID, tomorrow)
	req, _ = http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = server.Client().Do(req)
	require.NoError(t, err)
	var slotsResp []models.Slot
	json.NewDecoder(resp.Body).Decode(&slotsResp)
	require.NotEmpty(t, slotsResp)
	slotID := slotsResp[0].ID

	bookReq := map[string]interface{}{"slotId": slotID}
	body, _ = json.Marshal(bookReq)
	req, _ = http.NewRequest("POST", server.URL+"/bookings/create", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = server.Client().Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var bookResp models.Booking
	json.NewDecoder(resp.Body).Decode(&bookResp)
	bookingID := bookResp.ID

	cancelURL := fmt.Sprintf("%s/bookings/%s/cancel", server.URL, bookingID)
	req, _ = http.NewRequest("POST", cancelURL, nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = server.Client().Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var cancelResp models.Booking
	json.NewDecoder(resp.Body).Decode(&cancelResp)
	assert.Equal(t, "cancelled", cancelResp.Status)

	resp, err = server.Client().Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	json.NewDecoder(resp.Body).Decode(&cancelResp)
	assert.Equal(t, "cancelled", cancelResp.Status)
}

func getDummyToken(t *testing.T, server *httptest.Server, role string) string {
	body, _ := json.Marshal(map[string]string{"role": role})
	resp, err := http.Post(server.URL+"/dummyLogin", "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	var tr models.TokenResponse
	json.NewDecoder(resp.Body).Decode(&tr)
	return tr.Token
}