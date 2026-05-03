package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"booking/internal/model"
	"booking/internal/repository"
)

type mockBookingRepo struct {
	booking  *model.Booking
	bookings []*model.Booking
	total    int
	err      error
}

func (m *mockBookingRepo) Create(_ context.Context, _, _ uuid.UUID) (*model.Booking, error) {
	return m.booking, m.err
}
func (m *mockBookingRepo) GetBookingByID(_ context.Context, _ uuid.UUID) (*model.Booking, error) {
	return m.booking, m.err
}
func (m *mockBookingRepo) Cancel(_ context.Context, _ uuid.UUID) (*model.Booking, error) {
	return m.booking, m.err
}
func (m *mockBookingRepo) ListAll(_ context.Context, _, _ int) ([]*model.Booking, int, error) {
	return m.bookings, m.total, m.err
}
func (m *mockBookingRepo) ListByUserID(_ context.Context, _ uuid.UUID) ([]*model.Booking, error) {
	return m.bookings, m.err
}

type mockBookingSlotRepo struct {
	slot *model.Slot
	err  error
}

func (m *mockBookingSlotRepo) GetSlotByID(_ context.Context, _ uuid.UUID) (*model.Slot, error) {
	return m.slot, m.err
}

func futureSlot() *model.Slot {
	return &model.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  time.Now().Add(time.Hour),
		End:    time.Now().Add(90 * time.Minute),
	}
}

func pastSlot() *model.Slot {
	return &model.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  time.Now().Add(-time.Hour),
		End:    time.Now().Add(-30 * time.Minute),
	}
}

func TestBookingCreate_Success(t *testing.T) {
	slotRepo := &mockBookingSlotRepo{slot: futureSlot()}
	bookingRepo := &mockBookingRepo{booking: &model.Booking{ID: uuid.New(), Status: "active"}}
	svc := NewBookingService(bookingRepo, slotRepo)

	b, err := svc.Create(context.Background(), uuid.New(), uuid.New())
	require.NoError(t, err)
	assert.Equal(t, "active", b.Status)
}

func TestBookingCreate_SlotNotFound(t *testing.T) {
	svc := NewBookingService(&mockBookingRepo{}, &mockBookingSlotRepo{slot: nil})

	_, err := svc.Create(context.Background(), uuid.New(), uuid.New())
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestBookingCreate_SlotInPast(t *testing.T) {
	svc := NewBookingService(&mockBookingRepo{}, &mockBookingSlotRepo{slot: pastSlot()})

	_, err := svc.Create(context.Background(), uuid.New(), uuid.New())
	assert.ErrorIs(t, err, ErrSlotInPast)
}

func TestBookingCreate_AlreadyBooked(t *testing.T) {
	slotRepo := &mockBookingSlotRepo{slot: futureSlot()}
	bookingRepo := &mockBookingRepo{err: repository.ErrSlotAlreadyBooked}
	svc := NewBookingService(bookingRepo, slotRepo)

	_, err := svc.Create(context.Background(), uuid.New(), uuid.New())
	assert.ErrorIs(t, err, repository.ErrSlotAlreadyBooked)
}

func TestBookingCancel_Success(t *testing.T) {
	userID := uuid.New()
	bookingRepo := &mockBookingRepo{booking: &model.Booking{
		ID: uuid.New(), UserID: userID, Status: "active",
	}}
	svc := NewBookingService(bookingRepo, &mockBookingSlotRepo{})

	bookingRepo.booking.Status = "cancelled"
	b, err := svc.Cancel(context.Background(), uuid.New(), userID)
	require.NoError(t, err)
	assert.Equal(t, "cancelled", b.Status)
}

func TestBookingCancel_NotFound(t *testing.T) {
	svc := NewBookingService(&mockBookingRepo{booking: nil}, &mockBookingSlotRepo{})

	_, err := svc.Cancel(context.Background(), uuid.New(), uuid.New())
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestBookingCancel_Forbidden(t *testing.T) {
	bookingRepo := &mockBookingRepo{booking: &model.Booking{
		ID: uuid.New(), UserID: uuid.New(), Status: "active",
	}}
	svc := NewBookingService(bookingRepo, &mockBookingSlotRepo{})

	_, err := svc.Cancel(context.Background(), uuid.New(), uuid.New())
	assert.ErrorIs(t, err, ErrForbidden)
}

func TestBookingCancel_Idempotent(t *testing.T) {
	userID := uuid.New()
	bookingRepo := &mockBookingRepo{booking: &model.Booking{
		ID: uuid.New(), UserID: userID, Status: "cancelled",
	}}
	svc := NewBookingService(bookingRepo, &mockBookingSlotRepo{})

	b, err := svc.Cancel(context.Background(), uuid.New(), userID)
	require.NoError(t, err)
	assert.Equal(t, "cancelled", b.Status)
}

func TestListMy_EmptySlice(t *testing.T) {
	svc := NewBookingService(&mockBookingRepo{bookings: nil}, &mockBookingSlotRepo{})

	bookings, err := svc.ListMy(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.NotNil(t, bookings)
	assert.Empty(t, bookings)
}
