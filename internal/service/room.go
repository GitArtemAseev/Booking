package service

import (
	"context"

	"github.com/google/uuid"

	"booking/internal/model"
)

type RoomRepo interface {
	Create(ctx context.Context, name string, description *string, capacity *int) (*model.Room, error)
	GetRoomByID(ctx context.Context, id uuid.UUID) (*model.Room, error)
	List(ctx context.Context) ([]*model.Room, error)
}

type RoomService struct {
	rooms RoomRepo
}

func NewRoomService(rooms RoomRepo) *RoomService {
	return &RoomService{rooms: rooms}
}

func (s *RoomService) Create(ctx context.Context, name string, description *string, capacity *int) (*model.Room, error) {
	return s.rooms.Create(ctx, name, description, capacity)
}

func (s *RoomService) List(ctx context.Context) ([]*model.Room, error) {
	rooms, err := s.rooms.List(ctx)
	if err != nil {
		return nil, err
	}
	if rooms == nil {
		return []*model.Room{}, nil
	}
	return rooms, nil
}
