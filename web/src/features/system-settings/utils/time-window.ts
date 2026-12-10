/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import type { TFunction } from 'i18next'

/**
 * Repeating activation window shared by billing discounts and registration
 * limits. Every field may stay empty; an empty window restricts nothing.
 * weekdays and month_days intersect when both are set, and calendar conditions
 * follow the day the window started, so an overnight window (22:00-06:00)
 * keeps the selected day after midnight.
 */
export type TimeWindowSchedule = {
  timezone: string
  weekdays: number[]
  month_days: number[]
  start_time: string
  end_time: string
}

export type TimeWindowPeriod = 'daily' | 'weekly' | 'monthly'

/** Editable form state; `period` is a UI helper, not part of the payload. */
export type TimeWindowDraft = {
  enabled: boolean
  period: TimeWindowPeriod
  weekdays: number[]
  monthDays: number[]
  startTime: string
  endTime: string
  timezone: string
}

export type TimeWindowValidationError =
  | 'start_end_required'
  | 'start_end_equal'
  | 'time_range_required'
  | 'weekday_required'
  | 'month_day_required'

export const EMPTY_TIME_WINDOW_DRAFT: TimeWindowDraft = {
  enabled: false,
  period: 'daily',
  weekdays: [],
  monthDays: [],
  startTime: '',
  endTime: '',
  timezone: '',
}

function normalizeDayList(value: unknown, min: number, max: number): number[] {
  if (!Array.isArray(value)) return []
  const days = value.filter(
    (day): day is number => Number.isInteger(day) && day >= min && day <= max
  )
  return [...new Set(days)].sort((a, b) => a - b)
}

/**
 * Normalizes a stored schedule. Accepts the parsed object as well as the raw
 * option string ("", "null" or JSON), and drops anything unusable.
 */
export function parseTimeWindowSchedule(
  raw: unknown
): TimeWindowSchedule | null {
  let parsed = raw
  if (typeof parsed === 'string') {
    const trimmed = parsed.trim()
    if (!trimmed || trimmed === 'null') return null
    try {
      parsed = JSON.parse(trimmed)
    } catch {
      return null
    }
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return null
  }
  const item = parsed as Partial<TimeWindowSchedule>
  const schedule: TimeWindowSchedule = {
    timezone: typeof item.timezone === 'string' ? item.timezone.trim() : '',
    weekdays: normalizeDayList(item.weekdays, 0, 6),
    month_days: normalizeDayList(item.month_days, 1, 31),
    start_time: typeof item.start_time === 'string' ? item.start_time : '',
    end_time: typeof item.end_time === 'string' ? item.end_time : '',
  }
  return isTimeWindowScheduleEmpty(schedule) ? null : schedule
}

/** A schedule containing nothing but blank values restricts nothing. */
export function isTimeWindowScheduleEmpty(
  schedule: TimeWindowSchedule | null | undefined
): boolean {
  if (!schedule) return true
  return (
    !schedule.timezone?.trim() &&
    schedule.weekdays.length === 0 &&
    schedule.month_days.length === 0 &&
    !schedule.start_time?.trim() &&
    !schedule.end_time?.trim()
  )
}

export function getTimeWindowPeriod(
  schedule: TimeWindowSchedule | null
): TimeWindowPeriod {
  if (schedule && schedule.month_days.length > 0) return 'monthly'
  if (schedule && schedule.weekdays.length > 0) return 'weekly'
  return 'daily'
}

export function toTimeWindowDraft(
  schedule: TimeWindowSchedule | null
): TimeWindowDraft {
  if (!schedule || isTimeWindowScheduleEmpty(schedule)) {
    return EMPTY_TIME_WINDOW_DRAFT
  }
  return {
    enabled: true,
    period: getTimeWindowPeriod(schedule),
    weekdays: schedule.weekdays,
    monthDays: schedule.month_days,
    startTime: schedule.start_time,
    endTime: schedule.end_time,
    timezone: schedule.timezone,
  }
}

/** Returns the first problem of the draft, or null when it can be saved. */
export function validateTimeWindowDraft(
  draft: TimeWindowDraft
): TimeWindowValidationError | null {
  if (!draft.enabled) return null
  const hasStart = Boolean(draft.startTime)
  const hasEnd = Boolean(draft.endTime)
  if (hasStart !== hasEnd) return 'start_end_required'
  if (hasStart && draft.startTime === draft.endTime) return 'start_end_equal'
  if (draft.period === 'daily' && !hasStart) return 'time_range_required'
  if (draft.period === 'weekly' && draft.weekdays.length === 0) {
    return 'weekday_required'
  }
  if (draft.period === 'monthly' && draft.monthDays.length === 0) {
    return 'month_day_required'
  }
  return null
}

/** Builds the payload for a validated draft; disabled drafts save as null. */
export function buildTimeWindowSchedule(
  draft: TimeWindowDraft
): TimeWindowSchedule | null {
  if (!draft.enabled) return null
  return {
    timezone: draft.timezone.trim(),
    weekdays:
      draft.period === 'weekly'
        ? [...draft.weekdays].sort((a, b) => a - b)
        : [],
    month_days:
      draft.period === 'monthly'
        ? [...draft.monthDays].sort((a, b) => a - b)
        : [],
    start_time: draft.startTime,
    end_time: draft.endTime,
  }
}

export function timeWindowErrorMessage(
  error: TimeWindowValidationError,
  t: TFunction
): string {
  switch (error) {
    case 'start_end_required':
      return t('Start time and end time are required')
    case 'start_end_equal':
      return t('Start time and end time must differ')
    case 'time_range_required':
      return t('Fill in a time range or turn off the time limit')
    case 'weekday_required':
      return t('Select at least one weekday')
    case 'month_day_required':
      return t('Select at least one day of month')
  }
}

export function describeTimeWindow(
  schedule: TimeWindowSchedule | null,
  weekdayLabels: string[],
  t: TFunction
): string {
  if (!schedule) return t('Always active')
  const time =
    schedule.start_time && schedule.end_time
      ? `${schedule.start_time}–${schedule.end_time}`
      : ''
  if (schedule.month_days.length > 0) {
    const days = schedule.month_days.join(', ')
    return time
      ? t('Monthly on day {{days}}, {{time}}', { days, time })
      : t('Monthly on day {{days}}', { days })
  }
  if (schedule.weekdays.length > 0) {
    const days = schedule.weekdays
      .map((day) => weekdayLabels[day] ?? String(day))
      .join(', ')
    return time
      ? t('Weekly on {{days}}, {{time}}', { days, time })
      : t('Weekly on {{days}}', { days })
  }
  return time ? t('Daily {{time}}', { time }) : t('Always active')
}
