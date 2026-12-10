package operation_setting

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRegisterWindowAllowsEverythingWhenUnset(t *testing.T) {
	previous := registerSetting.Schedule
	t.Cleanup(func() { registerSetting.Schedule = previous })

	registerSetting.Schedule = nil
	assert.True(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 3, 0, 0, 0, time.UTC)))

	registerSetting.Schedule = &TimeWindowSchedule{}
	assert.True(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 3, 0, 0, 0, time.UTC)))
}

func TestRegisterWindowBlocksOutsideDailyRange(t *testing.T) {
	previous := registerSetting.Schedule
	t.Cleanup(func() { registerSetting.Schedule = previous })

	registerSetting.Schedule = &TimeWindowSchedule{
		Timezone:  "UTC",
		StartTime: "09:00",
		EndTime:   "18:00",
	}
	assert.True(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)))
	assert.True(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 17, 59, 0, 0, time.UTC)))
	assert.False(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 8, 59, 0, 0, time.UTC)))
	assert.False(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 18, 0, 0, 0, time.UTC)))
}

// A stored window that cannot be interpreted must never open registration
// outside its intended time.
func TestRegisterWindowInvalidScheduleBlocksRegistration(t *testing.T) {
	previous := registerSetting.Schedule
	t.Cleanup(func() { registerSetting.Schedule = previous })

	registerSetting.Schedule = &TimeWindowSchedule{StartTime: "09:00"}
	assert.False(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)))

	registerSetting.Schedule = &TimeWindowSchedule{Timezone: "Not/AZone", StartTime: "09:00", EndTime: "18:00"}
	assert.False(t, IsRegisterAllowedAt(time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)))
}
