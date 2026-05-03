package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"booking/internal/model"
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

func TestRoomCreate_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockRoomRepo{room: &model.Room{ID: id, Name: "Переговорка 1"}}
	svc := NewRoomService(repo)

	room, err := svc.Create(context.Background(), "Переговорка 1", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "Переговорка 1", room.Name)
}

func TestRoomCreate_Error(t *testing.T) {
	repo := &mockRoomRepo{err: errors.New("db error")}
	svc := NewRoomService(repo)

	_, err := svc.Create(context.Background(), "Переговорка 1", nil, nil)
	assert.Error(t, err)
}

func TestRoomList_ReturnsList(t *testing.T) {
	repo := &mockRoomRepo{rooms: []*model.Room{
		{ID: uuid.New(), Name: "Room A"},
		{ID: uuid.New(), Name: "Room B"},
	}}
	svc := NewRoomService(repo)

	rooms, err := svc.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, rooms, 2)
}

func TestRoomList_EmptyReturnsSlice(t *testing.T) {
	svc := NewRoomService(&mockRoomRepo{rooms: nil})

	rooms, err := svc.List(context.Background())
	require.NoError(t, err)
	assert.Empty(t, rooms)
	assert.NotNil(t, rooms)
}
