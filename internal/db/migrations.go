package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email      TEXT UNIQUE NOT NULL,
		role       TEXT NOT NULL CHECK (role IN ('admin', 'user')),
		password   TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS rooms (
		id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name        TEXT NOT NULL,
		description TEXT,
		capacity    INTEGER,
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS schedules (
		id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		room_id      UUID NOT NULL REFERENCES rooms(id) UNIQUE,
		days_of_week INTEGER[] NOT NULL,
		start_time   TEXT NOT NULL,
		end_time     TEXT NOT NULL
	)`,

	`CREATE TABLE IF NOT EXISTS slots (
		id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		room_id  UUID NOT NULL REFERENCES rooms(id),
		start_at TIMESTAMPTZ NOT NULL,
		end_at   TIMESTAMPTZ NOT NULL,
		UNIQUE (room_id, start_at)
	)`,

	`CREATE INDEX IF NOT EXISTS idx_slots_room_start ON slots (room_id, start_at)`,

	`CREATE TABLE IF NOT EXISTS bookings (
		id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		slot_id         UUID NOT NULL REFERENCES slots(id),
		user_id         UUID NOT NULL,
		status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
		conference_link TEXT,
		created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE UNIQUE INDEX IF NOT EXISTS idx_bookings_slot_active ON bookings (slot_id) WHERE status = 'active'`,
}

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	for _, q := range migrations {
		if _, err := pool.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
