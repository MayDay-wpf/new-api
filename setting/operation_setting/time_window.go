package operation_setting

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// TimeWindowSchedule 描述一段可重复的时间窗口，折扣规则与注册限制共用。
// 所有字段均可不填：窗口为空表示不限制。
// weekdays 与 month_days 同时填写时取交集；calendar 条件按窗口开始那天判断，
// 因此跨零点的窗口（如 22:00-06:00）凌晨部分仍属于前一天。
type TimeWindowSchedule struct {
	Timezone  string `json:"timezone,omitempty"`   // IANA 时区名，空 = 服务器本地时区
	Weekdays  []int  `json:"weekdays,omitempty"`   // 0=周日 … 6=周六，空 = 不限
	MonthDays []int  `json:"month_days,omitempty"` // 1…31，空 = 不限
	StartTime string `json:"start_time,omitempty"` // "HH:MM"，含起始时刻
	EndTime   string `json:"end_time,omitempty"`   // "HH:MM"，不含结束时刻，可跨零点
}

// IsEmpty reports whether the schedule imposes any restriction at all.
func (schedule *TimeWindowSchedule) IsEmpty() bool {
	if schedule == nil {
		return true
	}
	return strings.TrimSpace(schedule.Timezone) == "" &&
		len(schedule.Weekdays) == 0 &&
		len(schedule.MonthDays) == 0 &&
		strings.TrimSpace(schedule.StartTime) == "" &&
		strings.TrimSpace(schedule.EndTime) == ""
}

// Validate rejects a schedule that could never be interpreted consistently, so
// the runtime only ever sees well-formed windows.
func (schedule *TimeWindowSchedule) Validate() error {
	if schedule == nil {
		return nil
	}
	if timezone := strings.TrimSpace(schedule.Timezone); timezone != "" {
		if _, err := time.LoadLocation(timezone); err != nil {
			return fmt.Errorf("invalid timezone %q", timezone)
		}
	}
	for _, weekday := range schedule.Weekdays {
		if weekday < 0 || weekday > 6 {
			return fmt.Errorf("weekday must be between 0 (Sunday) and 6 (Saturday), got %d", weekday)
		}
	}
	for _, day := range schedule.MonthDays {
		if day < 1 || day > 31 {
			return fmt.Errorf("month day must be between 1 and 31, got %d", day)
		}
	}
	start, hasStart, startOK := parseTimeWindowClock(schedule.StartTime)
	end, hasEnd, endOK := parseTimeWindowClock(schedule.EndTime)
	if !startOK {
		return fmt.Errorf("invalid start time %q, expected HH:MM", schedule.StartTime)
	}
	if !endOK {
		return fmt.Errorf("invalid end time %q, expected HH:MM", schedule.EndTime)
	}
	if hasStart != hasEnd {
		return fmt.Errorf("start time and end time must be set together")
	}
	if hasStart && start == end {
		return fmt.Errorf("start time and end time must differ")
	}
	return nil
}

// IsActiveAt reports whether now falls inside the schedule's activation window.
// A nil or empty schedule is always active. A stored window that cannot be
// interpreted is treated as inactive, so a broken config never opens the gate
// outside its intended time.
func (schedule *TimeWindowSchedule) IsActiveAt(now time.Time) bool {
	if schedule.IsEmpty() {
		return true
	}
	location := time.Local
	if timezone := strings.TrimSpace(schedule.Timezone); timezone != "" {
		loaded, err := time.LoadLocation(timezone)
		if err != nil {
			return false
		}
		location = loaded
	}
	local := now.In(location)

	start, hasStart, startOK := parseTimeWindowClock(schedule.StartTime)
	end, hasEnd, endOK := parseTimeWindowClock(schedule.EndTime)
	if !startOK || !endOK || hasStart != hasEnd || (hasStart && start == end) {
		return false
	}

	// 跨零点的窗口凌晨部分属于前一天，日历条件要按窗口开始那天判断。
	calendarDay := local
	if hasStart && end < start && local.Hour()*60+local.Minute() < end {
		calendarDay = local.AddDate(0, 0, -1)
	}
	if len(schedule.Weekdays) > 0 && !slices.Contains(schedule.Weekdays, int(calendarDay.Weekday())) {
		return false
	}
	if len(schedule.MonthDays) > 0 && !slices.Contains(schedule.MonthDays, calendarDay.Day()) {
		return false
	}
	if !hasStart {
		return true
	}
	minutes := local.Hour()*60 + local.Minute()
	if end > start {
		return minutes >= start && minutes < end
	}
	return minutes >= start || minutes < end
}

// parseTimeWindowClock parses "HH:MM" into minutes since midnight. The second
// return value reports whether a time was configured at all; the third reports
// whether the value is valid.
func parseTimeWindowClock(value string) (int, bool, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false, true
	}
	parts := strings.Split(value, ":")
	if len(parts) != 2 || len(parts[0]) != 2 || len(parts[1]) != 2 {
		return 0, false, false
	}
	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, false, false
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, false, false
	}
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, false, false
	}
	return hour*60 + minute, true, true
}
