package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"booking/internal/model"
)

type SlotRepo interface {
	UpsertSlots(ctx context.Context, slots []*model.Slot) error
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*model.Slot, error)
}

type SlotService struct {
	slots     SlotRepo
	schedules ScheduleRepo
	rooms     RoomExistsChecker
}

func NewSlotService(slots SlotRepo, schedules ScheduleRepo, rooms RoomExistsChecker) *SlotService {
	return &SlotService{slots: slots, schedules: schedules, rooms: rooms}
}

func (s *SlotService) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*model.Slot, error) {
	room, err := s.rooms.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrNotFound
	}

	schedule, err := s.schedules.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if schedule == nil {
		return []*model.Slot{}, nil
	}

	generated, err := generateSlots(roomID, schedule, date)
	if err != nil {
		return nil, err
	}
	if len(generated) > 0 {
		if err := s.slots.UpsertSlots(ctx, generated); err != nil {
			return nil, err
		}
	}

	slots, err := s.slots.ListAvailable(ctx, roomID, date)
	if err != nil {
		return nil, err
	}
	if slots == nil {
		return []*model.Slot{}, nil
	}
	return slots, nil
}

func generateSlots(roomID uuid.UUID, schedule *model.Schedule, date time.Time) ([]*model.Slot, error) {
	weekday := isoWeekday(date.UTC().Weekday())
	if !containsDay(schedule.DaysOfWeek, weekday) {
		return nil, nil
	}

	start, err := parseTime(schedule.StartTime)
	if err != nil {
		return nil, fmt.Errorf("Неверный формат startTime: %w", err)
	}
	end, err := parseTime(schedule.EndTime)
	if err != nil {
		return nil, fmt.Errorf("Неверный формат endTime: %w", err)
	}

	base := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	slotStart := base.Add(time.Duration(start.hour)*time.Hour + time.Duration(start.min)*time.Minute)
	slotEnd := base.Add(time.Duration(end.hour)*time.Hour + time.Duration(end.min)*time.Minute)

	var slots []*model.Slot
	for slotStart.Add(30*time.Minute).Compare(slotEnd) <= 0 {
		next := slotStart.Add(30 * time.Minute)
		slots = append(slots, &model.Slot{
			ID:     uuid.New(),
			RoomID: roomID,
			Start:  slotStart,
			End:    next,
		})
		slotStart = next
	}
	return slots, nil
}

func isoWeekday(w time.Weekday) int {
	if w == time.Sunday {
		return 7
	}
	return int(w)
}

func containsDay(days []int, day int) bool {
	for _, d := range days {
		if d == day {
			return true
		}
	}
	return false
}

type hm struct{ hour, min int }

func parseTime(s string) (hm, error) {
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil {
		return hm{}, err
	}
	return hm{h, m}, nil
}
