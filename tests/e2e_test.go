package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"booking/internal/db"
	"booking/internal/router"
)

func setupApp(t *testing.T) *gin.Engine {
	t.Helper()

	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/booking?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	require.NoError(t, err, "Не удалось подключиться к БД")
	t.Cleanup(func() { pool.Close() })

	require.NoError(t, db.RunMigrations(ctx, pool))

	_, err = pool.Exec(ctx, `TRUNCATE bookings, slots, schedules, rooms, users RESTART IDENTITY CASCADE`)
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	router.Setup(r, pool, logrus.New(), "test-secret")
	return r
}

func apiPost(r *gin.Engine, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func apiGet(r *gin.Engine, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func dummyToken(t *testing.T, r *gin.Engine, role string) string {
	t.Helper()
	w := apiPost(r, "/dummyLogin", "", `{"role":"`+role+`"}`)
	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp["token"]
}

func TestE2E_CreateBooking(t *testing.T) {
	r := setupApp(t)
	adminToken := dummyToken(t, r, "admin")
	userToken := dummyToken(t, r, "user")

	w := apiPost(r, "/rooms/create", adminToken, `{"name":"Room"}`)
	require.Equal(t, http.StatusCreated, w.Code)
	var roomResp map[string]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &roomResp))
	roomID := roomResp["room"]["id"].(string)

	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	isoDay := isoWeekday(tomorrow.Weekday())
	w = apiPost(r, "/rooms/"+roomID+"/schedule/create", adminToken,
		`{"daysOfWeek":[`+strconv.Itoa(isoDay)+`],"startTime":"09:00","endTime":"10:00"}`)
	require.Equal(t, http.StatusCreated, w.Code)

	dateStr := tomorrow.Format("2006-01-02")
	w = apiGet(r, "/rooms/"+roomID+"/slots/list?date="+dateStr, userToken)
	require.Equal(t, http.StatusOK, w.Code)
	var slotsResp map[string][]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &slotsResp))
	require.NotEmpty(t, slotsResp["slots"], "Cлоты должны быть сгенерированы")
	slotID := slotsResp["slots"][0]["id"].(string)

	w = apiPost(r, "/bookings/create", userToken, `{"slotId":"`+slotID+`"}`)
	require.Equal(t, http.StatusCreated, w.Code)
	var bookingResp map[string]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &bookingResp))
	assert.Equal(t, "active", bookingResp["booking"]["status"])
	assert.Equal(t, slotID, bookingResp["booking"]["slotId"])

	w = apiGet(r, "/rooms/"+roomID+"/slots/list?date="+dateStr, userToken)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &slotsResp))
	for _, s := range slotsResp["slots"] {
		assert.NotEqual(t, slotID, s["id"], "Забронированный слот не должен быть в списке свободных")
	}
}

func TestE2E_CancelBooking(t *testing.T) {
	r := setupApp(t)
	adminToken := dummyToken(t, r, "admin")
	userToken := dummyToken(t, r, "user")

	w := apiPost(r, "/rooms/create", adminToken, `{"name":"Cancel Room"}`)
	require.Equal(t, http.StatusCreated, w.Code)
	var roomResp map[string]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &roomResp))
	roomID := roomResp["room"]["id"].(string)

	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	isoDay := isoWeekday(tomorrow.Weekday())
	w = apiPost(r, "/rooms/"+roomID+"/schedule/create", adminToken,
		`{"daysOfWeek":[`+strconv.Itoa(isoDay)+`],"startTime":"14:00","endTime":"15:00"}`)
	require.Equal(t, http.StatusCreated, w.Code)

	dateStr := tomorrow.Format("2006-01-02")
	w = apiGet(r, "/rooms/"+roomID+"/slots/list?date="+dateStr, userToken)
	require.Equal(t, http.StatusOK, w.Code)
	var slotsResp map[string][]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &slotsResp))
	require.NotEmpty(t, slotsResp["slots"])
	slotID := slotsResp["slots"][0]["id"].(string)

	w = apiPost(r, "/bookings/create", userToken, `{"slotId":"`+slotID+`"}`)
	require.Equal(t, http.StatusCreated, w.Code)
	var bookingResp map[string]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &bookingResp))
	bookingID := bookingResp["booking"]["id"].(string)

	for i := 0; i < 2; i++ {
		w = apiPost(r, "/bookings/"+bookingID+"/cancel", userToken, "")
		require.Equal(t, http.StatusOK, w.Code)
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &bookingResp))
		assert.Equal(t, "cancelled", bookingResp["booking"]["status"])
	}

	w = apiGet(r, "/rooms/"+roomID+"/slots/list?date="+dateStr, userToken)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &slotsResp))
	found := false
	for _, s := range slotsResp["slots"] {
		if s["id"] == slotID {
			found = true
		}
	}
	assert.True(t, found, "Слот должен снова быть свободен после отмены")
}

func isoWeekday(w time.Weekday) int {
	if w == time.Sunday {
		return 7
	}
	return int(w)
}
