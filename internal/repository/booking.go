package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"booking/internal/model"
)

var ErrSlotAlreadyBooked = errors.New("Слот уже занят")

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, slotID, userID uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := r.db.QueryRow(ctx,
		`INSERT INTO bookings (slot_id, user_id)
		 VALUES ($1, $2)
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		slotID, userID,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		if isUniqueError(err) {
			return nil, ErrSlotAlreadyBooked
		}
		return nil, err
	}
	return &b, nil
}

func (r *BookingRepository) GetBookingByID(ctx context.Context, id uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := r.db.QueryRow(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings WHERE id = $1`, id,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &b, err
}

func (r *BookingRepository) Cancel(ctx context.Context, id uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := r.db.QueryRow(ctx,
		`UPDATE bookings SET status = 'cancelled'
		 WHERE id = $1
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`, id,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	return &b, err
}

func (r *BookingRepository) ListAll(ctx context.Context, page, pageSize int) ([]*model.Booking, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings ORDER BY created_at DESC
		 LIMIT $1 OFFSET $2`,
		pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []*model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, &b)
	}
	return bookings, total, rows.Err()
}

func (r *BookingRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Booking, error) {
	rows, err := r.db.Query(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		 FROM bookings b
		 JOIN slots s ON s.id = b.slot_id
		 WHERE b.user_id = $1 AND s.start_at >= NOW()
		 ORDER BY s.start_at`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, &b)
	}
	return bookings, rows.Err()
}
