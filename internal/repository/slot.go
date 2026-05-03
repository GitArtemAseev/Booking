package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"booking/internal/model"
)

type SlotRepository struct {
	db *pgxpool.Pool
}

func NewSlotRepository(db *pgxpool.Pool) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) GetSlotByID(ctx context.Context, id uuid.UUID) (*model.Slot, error) {
	var s model.Slot
	err := r.db.QueryRow(ctx,
		`SELECT id, room_id, start_at, end_at FROM slots WHERE id = $1`, id,
	).Scan(&s.ID, &s.RoomID, &s.Start, &s.End)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &s, err
}

func (r *SlotRepository) UpsertSlots(ctx context.Context, slots []*model.Slot) error {
	for _, s := range slots {
		_, err := r.db.Exec(ctx,
			`INSERT INTO slots (id, room_id, start_at, end_at)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (room_id, start_at) DO NOTHING`,
			s.ID, s.RoomID, s.Start, s.End,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *SlotRepository) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*model.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	rows, err := r.db.Query(ctx,
		`SELECT s.id, s.room_id, s.start_at, s.end_at
		 FROM slots s
		 LEFT JOIN bookings b ON b.slot_id = s.id AND b.status = 'active'
		 WHERE s.room_id = $1
		   AND s.start_at >= $2
		   AND s.start_at < $3
		   AND b.id IS NULL
		 ORDER BY s.start_at`,
		roomID, dayStart, dayEnd,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*model.Slot
	for rows.Next() {
		var s model.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.Start, &s.End); err != nil {
			return nil, err
		}
		result = append(result, &s)
	}
	return result, rows.Err()
}
