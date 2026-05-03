package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"booking/internal/model"
)

var testRoomID = uuid.New()

func schedule(days []int, start, end string) *model.Schedule {
	return &model.Schedule{
		ID:         uuid.New(),
		RoomID:     testRoomID,
		DaysOfWeek: days,
		StartTime:  start,
		EndTime:    end,
	}
}

func date(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func TestGenerateSlots_CorrectCount(t *testing.T) {
	slots, err := generateSlots(testRoomID, schedule([]int{1}, "09:00", "11:00"), date(2024, 6, 10))
	require.NoError(t, err)
	assert.Len(t, slots, 4)
}

func TestGenerateSlots_CorrectTimes(t *testing.T) {
	slots, err := generateSlots(testRoomID, schedule([]int{1}, "09:00", "10:00"), date(2024, 6, 10))
	require.NoError(t, err)
	require.Len(t, slots, 2)

	assert.Equal(t, "09:00", slots[0].Start.UTC().Format("15:04"))
	assert.Equal(t, "09:30", slots[0].End.UTC().Format("15:04"))
	assert.Equal(t, "09:30", slots[1].Start.UTC().Format("15:04"))
	assert.Equal(t, "10:00", slots[1].End.UTC().Format("15:04"))
}

func TestGenerateSlots_WrongDay(t *testing.T) {
	slots, err := generateSlots(testRoomID, schedule([]int{2}, "09:00", "10:00"), date(2024, 6, 10))
	require.NoError(t, err)
	assert.Empty(t, slots)
}

func TestGenerateSlots_Sunday(t *testing.T) {
	slots, err := generateSlots(testRoomID, schedule([]int{7}, "10:00", "11:00"), date(2024, 6, 16))
	require.NoError(t, err)
	assert.Len(t, slots, 2)
}

func TestGenerateSlots_StableUUIDs(t *testing.T) {
	s := schedule([]int{1}, "09:00", "10:00")
	slots1, _ := generateSlots(testRoomID, s, date(2024, 6, 10))
	slots2, _ := generateSlots(testRoomID, s, date(2024, 6, 10))

	assert.NotEqual(t, slots1[0].ID, slots2[0].ID)
}

func TestIsoWeekday(t *testing.T) {
	assert.Equal(t, 1, isoWeekday(time.Monday))
	assert.Equal(t, 7, isoWeekday(time.Sunday))
	assert.Equal(t, 6, isoWeekday(time.Saturday))
}
