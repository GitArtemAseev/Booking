package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"booking/internal/model"
)

var ErrNotFound = errors.New("не найдено")

type ScheduleRepo interface {
	Create(ctx context.Context, roomID uuid.UUID, days []int, startTime, endTime string) (*model.Schedule, error)
	GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error)
}

type RoomExistsChecker interface {
	GetRoomByID(ctx context.Context, id uuid.UUID) (*model.Room, error)
}

type ScheduleService struct {
	schedules ScheduleRepo
	rooms     RoomExistsChecker
}

func NewScheduleService(schedules ScheduleRepo, rooms RoomExistsChecker) *ScheduleService {
	return &ScheduleService{schedules: schedules, rooms: rooms}
}

func (s *ScheduleService) Create(ctx context.Context, roomID uuid.UUID, days []int, startTime, endTime string) (*model.Schedule, error) {
	room, err := s.rooms.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrNotFound
	}

	for _, d := range days {
		if d < 1 || d > 7 {
			return nil, errors.New("день недели должен быть от 1 до 7")
		}
	}

	schedule, err := s.schedules.Create(ctx, roomID, days, startTime, endTime)
	if err != nil {
		return nil, err
	}
	return schedule, nil
}
