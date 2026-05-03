package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"

	"booking/internal/middleware"
	"booking/internal/model"
	"booking/internal/service"
)

type mockRoomRepo struct {
	room  *model.Room
	rooms []*model.Room
	err   error
}

func (m *mockRoomRepo) Create(_ context.Context, _ string, _ *string, _ *int) (*model.Room, error) {
	return m.room, m.err
}

func (m *mockRoomRepo) GetRoomByID(_ context.Context, _ uuid.UUID) (*model.Room, error) {
	return m.room, m.err
}

func (m *mockRoomRepo) List(_ context.Context) ([]*model.Room, error) {
	return m.rooms, m.err
}

func setupRoomRouter(repo service.RoomRepo, role string) *gin.Engine {
	svc := service.NewRoomService(repo)
	h := NewRoomHandler(svc, logrus.New())

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.CtxRole, role)
		c.Next()
	})
	r.POST("/rooms/create", h.Create)
	r.GET("/rooms/list", h.List)
	return r
}

func TestRoomCreate_Admin(t *testing.T) {
	id := uuid.New()
	repo := &mockRoomRepo{room: &model.Room{ID: id, Name: "Room 1"}}
	r := setupRoomRouter(repo, "admin")

	req := httptest.NewRequest(http.MethodPost, "/rooms/create",
		strings.NewReader(`{"name":"Room 1"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestRoomCreate_MissingName(t *testing.T) {
	r := setupRoomRouter(&mockRoomRepo{}, "admin")

	req := httptest.NewRequest(http.MethodPost, "/rooms/create",
		strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoomList_OK(t *testing.T) {
	repo := &mockRoomRepo{rooms: []*model.Room{
		{ID: uuid.New(), Name: "Room A"},
	}}
	r := setupRoomRouter(repo, "user")

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Room A")
}

func TestRoomList_DBError(t *testing.T) {
	repo := &mockRoomRepo{err: errors.New("db error")}
	r := setupRoomRouter(repo, "user")

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
