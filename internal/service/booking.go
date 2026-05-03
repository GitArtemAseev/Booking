package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"booking/internal/model"
)

var (
	ErrForbidden  = errors.New("Доступ запрещён")
	ErrSlotInPast = errors.New("Нельзя забронировать прошедший слот")
)

type BookingRepo interface {
	Create(ctx context.Context, slotID, userID uuid.UUID) (*model.Booking, error)
	GetBookingByID(ctx context.Context, id uuid.UUID) (*model.Booking, error)
	Cancel(ctx context.Context, id uuid.UUID) (*model.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) ([]*model.Booking, int, error)
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]*model.Booking, error)
}

type BookingSlotRepo interface {
	GetSlotByID(ctx context.Context, id uuid.UUID) (*model.Slot, error)
}

type BookingService struct {
	bookings BookingRepo
	slots    BookingSlotRepo
}

func NewBookingService(bookings BookingRepo, slots BookingSlotRepo) *BookingService {
	return &BookingService{bookings: bookings, slots: slots}
}

func (s *BookingService) Create(ctx context.Context, slotID, userID uuid.UUID) (*model.Booking, error) {
	slot, err := s.slots.GetSlotByID(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot == nil {
		return nil, ErrNotFound
	}
	if slot.Start.Before(time.Now().UTC()) {
		return nil, ErrSlotInPast
	}
	return s.bookings.Create(ctx, slotID, userID)
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, userID uuid.UUID) (*model.Booking, error) {
	booking, err := s.bookings.GetBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, ErrNotFound
	}
	if booking.UserID != userID {
		return nil, ErrForbidden
	}
	if booking.Status == "cancelled" {
		return booking, nil
	}
	return s.bookings.Cancel(ctx, bookingID)
}

func (s *BookingService) ListAll(ctx context.Context, page, pageSize int) ([]*model.Booking, int, error) {
	bookings, total, err := s.bookings.ListAll(ctx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	if bookings == nil {
		bookings = []*model.Booking{}
	}
	return bookings, total, nil
}

func (s *BookingService) ListMy(ctx context.Context, userID uuid.UUID) ([]*model.Booking, error) {
	bookings, err := s.bookings.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if bookings == nil {
		return []*model.Booking{}, nil
	}
	return bookings, nil
}
