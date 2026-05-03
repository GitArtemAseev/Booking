package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"booking/internal/model"
)

type RoomRepository struct {
	db *pgxpool.Pool
}

func NewRoomRepository(db *pgxpool.Pool) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, name string, description *string, capacity *int) (*model.Room, error) {
	var room model.Room
	err := r.db.QueryRow(ctx,
		`INSERT INTO rooms (name, description, capacity)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, description, capacity, created_at`,
		name, description, capacity,
	).Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	return &room, err
}

func (r *RoomRepository) GetRoomByID(ctx context.Context, id uuid.UUID) (*model.Room, error) {
	var room model.Room
	err := r.db.QueryRow(ctx,
		`SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`,
		id,
	).Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &room, err
}

func (r *RoomRepository) List(ctx context.Context) ([]*model.Room, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*model.Room
	for rows.Next() {
		var room model.Room
		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, &room)
	}
	return rooms, rows.Err()
}
