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
import { Activity, Timer, Users, type LucideIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { StaticDataTable } from '@/components/data-table/static/static-data-table'
import { EmptyState } from '@/components/empty-state'
import { StatusBadge } from '@/components/status-badge'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

import { useGroupConcurrencyUsage } from '../hooks/use-group-concurrency-usage'
import type { GroupConcurrencyUsageEntry } from '../types'

const sectionCardClassName = 'min-w-0 shadow-none'
const sectionHeaderClassName = 'gap-2 border-b'

type UsageStatProps = {
  icon: LucideIcon
  label: string
  value: number
}

function UsageStat({ icon: Icon, label, value }: UsageStatProps) {
  return (
    <div className='bg-muted/20 rounded-lg border p-3'>
      <div className='text-muted-foreground flex items-center gap-1.5 text-xs'>
        <Icon className='size-3.5 shrink-0' aria-hidden='true' />
        <span className='truncate'>{label}</span>
      </div>
      <div className='mt-1 text-2xl font-semibold tabular-nums'>{value}</div>
    </div>
  )
}

function UsageCell({ row }: { row: GroupConcurrencyUsageEntry }) {
  const limit = row.limit > 0 ? row.limit : 0
  const percentage = limit > 0 ? Math.min(100, (row.active / limit) * 100) : 0
  const saturated = limit > 0 && row.active >= limit

  return (
    <div className='flex min-w-40 items-center gap-2'>
      <span className='min-w-20 shrink-0 text-sm font-medium tabular-nums'>
        {row.active}
        <span className='text-muted-foreground font-normal'>
          {' / '}
          {limit > 0 ? limit : '∞'}
        </span>
      </span>
      {limit > 0 && (
        <div className='bg-muted h-1.5 w-20 shrink-0 overflow-hidden rounded-full'>
          <div
            className={
              saturated
                ? 'bg-warning h-full rounded-full transition-[width] duration-300'
                : 'bg-success h-full rounded-full transition-[width] duration-300'
            }
            style={{ width: `${percentage}%` }}
          />
        </div>
      )}
    </div>
  )
}

export function GroupConcurrencyUsageCard() {
  const { t } = useTranslation()
  const { usage, limits, isLoading, isError } = useGroupConcurrencyUsage()
  const activeTotal = usage.reduce((total, row) => total + row.active, 0)
  const waitingTotal = usage.reduce((total, row) => total + row.waiting, 0)
  const engagedUsers = new Set(
    usage.map((row) => `${row.group}:${row.user_id}`)
  ).size
  const hasConfiguredLimits = Object.values(limits).some((limit) => limit > 0)

  return (
    <Card className={sectionCardClassName}>
      <CardHeader className={sectionHeaderClassName}>
        <div className='flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between'>
          <div>
            <CardTitle>{t('Concurrency usage')}</CardTitle>
            <CardDescription>
              {t(
                'Live per-user concurrency for saved group limits, refreshed every 2 seconds.'
              )}
            </CardDescription>
          </div>
          <StatusBadge
            variant={isError ? 'danger' : 'success'}
            pulse={!isError}
            copyable={false}
            className='sm:mt-0.5'
          >
            {isError ? t('Offline') : t('Live')}
          </StatusBadge>
        </div>
      </CardHeader>
      <CardContent className='space-y-4'>
        {isLoading ? (
          <div className='text-muted-foreground flex min-h-32 items-center justify-center text-sm'>
            {t('Loading live usage...')}
          </div>
        ) : (
          <>
            <div className='grid gap-3 sm:grid-cols-3'>
              <UsageStat
                icon={Activity}
                label={t('Active requests')}
                value={activeTotal}
              />
              <UsageStat
                icon={Timer}
                label={t('Queued requests')}
                value={waitingTotal}
              />
              <UsageStat
                icon={Users}
                label={t('Users engaged')}
                value={engagedUsers}
              />
            </div>

            {isError && (
              <p className='text-destructive text-sm'>
                {t('Failed to load live concurrency usage.')}
              </p>
            )}
            {!isError && usage.length === 0 && (
              <EmptyState
                className='min-h-40'
                title={t('No active requests right now.')}
                description={
                  hasConfiguredLimits
                    ? undefined
                    : t(
                        'Set a per-user concurrency limit above to start tracking usage.'
                      )
                }
              />
            )}
            {!isError && usage.length > 0 && (
              <StaticDataTable
                tableClassName='min-w-[760px]'
                tableProps={{ 'aria-label': t('Concurrency usage') }}
                data={usage}
                getRowKey={(row) => `${row.group}:${row.user_id}`}
                columns={[
                  {
                    id: 'group',
                    header: t('Group'),
                    className: 'min-w-32',
                    cell: (row) => (
                      <span className='font-medium'>{row.group}</span>
                    ),
                  },
                  {
                    id: 'user',
                    header: t('User'),
                    className: 'min-w-40',
                    cell: (row) => (
                      <span className='font-medium'>
                        {row.username || `#${row.user_id}`}
                      </span>
                    ),
                  },
                  {
                    id: 'active',
                    header: t('In use'),
                    className: 'min-w-44',
                    cell: (row) => <UsageCell row={row} />,
                  },
                  {
                    id: 'waiting',
                    header: t('Waiting'),
                    className: 'w-24',
                    cell: (row) =>
                      row.waiting > 0 ? (
                        <StatusBadge
                          variant='warning'
                          copyable={false}
                          label={String(row.waiting)}
                        />
                      ) : (
                        <span className='text-muted-foreground text-sm tabular-nums'>
                          0
                        </span>
                      ),
                  },
                ]}
              />
            )}
          </>
        )}
      </CardContent>
    </Card>
  )
}
