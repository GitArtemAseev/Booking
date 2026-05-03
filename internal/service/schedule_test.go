package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"booking/internal/model"
	"booking/internal/repository"
)

type mockScheduleRepo struct {
	schedule *model.Schedule
	err      error
}

func (m *mockScheduleRepo) Create(_ context.Context, _ uuid.UUID, _ []int, _, _ string) (*model.Schedule, error) {
	return m.schedule, m.err
}

func (m *mockScheduleRepo) GetScheduleByRoomID(_ context.Context, _ uuid.UUID) (*model.Schedule, error) {
	return m.schedule, m.err
}

type mockRoomChecker struct {
	room *model.Room
	err  error
}

func (m *mockRoomChecker) GetRoomByID(_ context.Context, _ uuid.UUID) (*model.Room, error) {
	return m.room, m.err
}

func TestScheduleCreate_Success(t *testing.T) {
	roomID := uuid.New()
	schedRepo := &mockScheduleRepo{schedule: &model.Schedule{
		ID: uuid.New(), RoomID: roomID, DaysOfWeek: []int{1, 2}, StartTime: "09:00", EndTime: "18:00",
	}}
	svc := NewScheduleService(schedRepo, &mockRoomChecker{room: &model.Room{ID: roomID}})

	s, err := svc.Create(context.Background(), roomID, []int{1, 2}, "09:00", "18:00")
	require.NoError(t, err)
	assert.Equal(t, roomID, s.RoomID)
}

func TestScheduleCreate_RoomNotFound(t *testing.T) {
	svc := NewScheduleService(&mockScheduleRepo{}, &mockRoomChecker{room: nil})

	_, err := svc.Create(context.Background(), uuid.New(), []int{1}, "09:00", "18:00")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestScheduleCreate_AlreadyExists(t *testing.T) {
	roomID := uuid.New()
	schedRepo := &mockScheduleRepo{err: repository.ErrScheduleExists}
	svc := NewScheduleService(schedRepo, &mockRoomChecker{room: &model.Room{ID: roomID}})

	_, err := svc.Create(context.Background(), roomID, []int{1}, "09:00", "18:00")
	assert.ErrorIs(t, err, repository.ErrScheduleExists)
}

func TestScheduleCreate_InvalidDay(t *testing.T) {
	roomID := uuid.New()
	svc := NewScheduleService(&mockScheduleRepo{}, &mockRoomChecker{room: &model.Room{ID: roomID}})

	_, err := svc.Create(context.Background(), roomID, []int{0, 8}, "09:00", "18:00")
	assert.Error(t, err)
}
