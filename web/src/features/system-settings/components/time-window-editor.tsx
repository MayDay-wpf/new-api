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
import { useMemo, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { COMMON_TIMEZONES } from '@/features/pricing/lib/billing-expr'
import { toIntlLocale } from '@/i18n/languages'

import type { TimeWindowDraft, TimeWindowPeriod } from '../utils/time-window'
import { getWeekdayLabels } from '../utils/weekday-labels'
import { SettingsSwitchField } from './settings-form-layout'

type TimeWindowEditorProps = {
  idPrefix: string
  draft: TimeWindowDraft
  onChange: (draft: TimeWindowDraft) => void
  switchLabel?: string
  switchDescription?: ReactNode
}

/**
 * Reusable editor for the repeating time window. The surrounding container,
 * validation and persistence stay with the caller.
 */
export function TimeWindowEditor(props: TimeWindowEditorProps) {
  const { t, i18n } = useTranslation()
  const draft = props.draft

  const weekdayLabels = useMemo(
    () =>
      getWeekdayLabels(toIntlLocale(i18n.resolvedLanguage || i18n.language)),
    [i18n.language, i18n.resolvedLanguage]
  )

  const timezoneOptions = useMemo(() => {
    const options = COMMON_TIMEZONES.map((zone) => ({
      value: zone.value,
      label: zone.label,
    }))
    const current = draft.timezone.trim()
    if (current && !options.some((option) => option.value === current)) {
      options.push({ value: current, label: current })
    }
    return options
  }, [draft.timezone])

  return (
    <div className='space-y-3'>
      <SettingsSwitchField
        controlId={`${props.idPrefix}-enabled`}
        checked={draft.enabled}
        onCheckedChange={(enabled) => props.onChange({ ...draft, enabled })}
        label={props.switchLabel ?? t('Limit to a time window')}
        description={props.switchDescription}
        className='py-0'
      />

      {draft.enabled && (
        <div className='space-y-3'>
          <div className='grid gap-3 sm:grid-cols-2'>
            <div className='grid gap-1.5'>
              <Label htmlFor={`${props.idPrefix}-period`}>{t('Repeat')}</Label>
              <NativeSelect
                id={`${props.idPrefix}-period`}
                className='w-full'
                value={draft.period}
                onChange={(event) =>
                  props.onChange({
                    ...draft,
                    period: event.target.value as TimeWindowPeriod,
                  })
                }
              >
                <NativeSelectOption value='daily'>
                  {t('Daily')}
                </NativeSelectOption>
                <NativeSelectOption value='weekly'>
                  {t('Weekly')}
                </NativeSelectOption>
                <NativeSelectOption value='monthly'>
                  {t('Monthly')}
                </NativeSelectOption>
              </NativeSelect>
            </div>
            <div className='grid gap-1.5'>
              <Label htmlFor={`${props.idPrefix}-timezone`}>
                {t('Timezone')}
              </Label>
              <NativeSelect
                id={`${props.idPrefix}-timezone`}
                className='w-full'
                value={draft.timezone}
                onChange={(event) =>
                  props.onChange({ ...draft, timezone: event.target.value })
                }
              >
                <NativeSelectOption value=''>
                  {t('Server time')}
                </NativeSelectOption>
                {timezoneOptions.map((zone) => (
                  <NativeSelectOption key={zone.value} value={zone.value}>
                    {zone.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </div>
          </div>

          {draft.period === 'weekly' && (
            <div className='grid gap-1.5'>
              <Label>{t('Weekdays')}</Label>
              <ToggleGroup
                multiple
                variant='outline'
                size='sm'
                spacing={1}
                className='flex-wrap'
                aria-label={t('Weekdays')}
                value={draft.weekdays.map(String)}
                onValueChange={(values) =>
                  props.onChange({
                    ...draft,
                    weekdays: values.map(Number).sort((a, b) => a - b),
                  })
                }
              >
                {weekdayLabels.map((label, day) => (
                  <ToggleGroupItem
                    key={label}
                    value={String(day)}
                    className='aria-pressed:border-primary aria-pressed:bg-primary aria-pressed:text-primary-foreground min-w-9 px-2'
                  >
                    {label}
                  </ToggleGroupItem>
                ))}
              </ToggleGroup>
            </div>
          )}

          {draft.period === 'monthly' && (
            <div className='grid gap-1.5'>
              <Label>{t('Days of month')}</Label>
              <ToggleGroup
                multiple
                variant='outline'
                size='sm'
                spacing={1}
                className='flex-wrap'
                aria-label={t('Days of month')}
                value={draft.monthDays.map(String)}
                onValueChange={(values) =>
                  props.onChange({
                    ...draft,
                    monthDays: values.map(Number).sort((a, b) => a - b),
                  })
                }
              >
                {Array.from({ length: 31 }, (_, index) => index + 1).map(
                  (day) => (
                    <ToggleGroupItem
                      key={day}
                      value={String(day)}
                      className='aria-pressed:border-primary aria-pressed:bg-primary aria-pressed:text-primary-foreground min-w-8 px-0 tabular-nums'
                    >
                      {day}
                    </ToggleGroupItem>
                  )
                )}
              </ToggleGroup>
            </div>
          )}

          <div className='grid gap-3 sm:grid-cols-2'>
            <div className='grid gap-1.5'>
              <Label htmlFor={`${props.idPrefix}-start`}>
                {t('Start time')}
              </Label>
              <Input
                id={`${props.idPrefix}-start`}
                type='time'
                step={60}
                value={draft.startTime}
                onChange={(event) =>
                  props.onChange({ ...draft, startTime: event.target.value })
                }
              />
            </div>
            <div className='grid gap-1.5'>
              <Label htmlFor={`${props.idPrefix}-end`}>{t('End time')}</Label>
              <Input
                id={`${props.idPrefix}-end`}
                type='time'
                step={60}
                value={draft.endTime}
                onChange={(event) =>
                  props.onChange({ ...draft, endTime: event.target.value })
                }
              />
            </div>
          </div>
          <p className='text-muted-foreground text-xs'>
            {t(
              'Leave both times empty for an all-day window. End time is exclusive, so 22:00–06:00 crosses midnight and still uses the selected day.'
            )}
          </p>
        </div>
      )}
    </div>
  )
}
