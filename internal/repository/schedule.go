package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"booking/internal/model"
)

var ErrScheduleExists = errors.New("Расписание для переговорки уже существует")

type ScheduleRepository struct {
	db *pgxpool.Pool
}

func NewScheduleRepository(db *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(ctx context.Context, roomID uuid.UUID, days []int, startTime, endTime string) (*model.Schedule, error) {
	var s model.Schedule
	err := r.db.QueryRow(ctx,
		`INSERT INTO schedules (room_id, days_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, room_id, days_of_week, start_time, end_time`,
		roomID, days, startTime, endTime,
	).Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime)
	if err != nil {
		if isUniqueError(err) {
			return nil, ErrScheduleExists
		}
		return nil, err
	}
	return &s, nil
}

func (r *ScheduleRepository) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error) {
	var s model.Schedule
	err := r.db.QueryRow(ctx,
		`SELECT id, room_id, days_of_week, start_time, end_time
		 FROM schedules WHERE room_id = $1`,
		roomID,
	).Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &s, err
}
