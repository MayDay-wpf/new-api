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
import { useQuery } from '@tanstack/react-query'
import { getRouteApi, useNavigate } from '@tanstack/react-router'
import { useCallback, useEffect, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'
import type { NavGroup } from '@/components/layout/types'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from '@/components/ui/empty'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
} from '@/components/ui/select'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { CacheStatsDialog } from '@/features/system-settings/general/channel-affinity/cache-stats-dialog'
import { useSidebarConfig } from '@/hooks/use-sidebar-config'

import { getLogArchiveMonths } from './api'
import { UserInfoDialog } from './components/dialogs/user-info-dialog'
import {
  type LogsViewScope,
  UsageLogsProvider,
  useLogsViewScope,
  useUsageLogsContext,
} from './components/usage-logs-provider'
import { UsageLogsTable } from './components/usage-logs-table'
import {
  isUsageLogsSectionId,
  USAGE_LOGS_DEFAULT_SECTION,
  type UsageLogsSectionId,
} from './section-registry'

const route = getRouteApi('/_authenticated/usage-logs/$section')
const TASK_LOG_SECTIONS = ['drawing', 'task'] as const

const SECTION_META: Record<UsageLogsSectionId, { titleKey: string }> = {
  common: {
    titleKey: 'Common Logs',
  },
  drawing: {
    titleKey: 'Drawing Logs',
  },
  task: {
    titleKey: 'Task Logs',
  },
  archive: {
    titleKey: 'Archived Logs',
  },
}

function formatArchiveMonth(month: string) {
  return month.length === 6 ? `${month.slice(0, 4)}-${month.slice(4)}` : month
}

function UsageLogsContent() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const params = route.useParams()
  const search = route.useSearch()
  const activeCategory: UsageLogsSectionId =
    params.section && isUsageLogsSectionId(params.section)
      ? params.section
      : USAGE_LOGS_DEFAULT_SECTION
  const isArchive = activeCategory === 'archive'
  const archiveMonth =
    typeof search.month === 'string' ? search.month : ''
  const {
    selectedUserId,
    userInfoDialogOpen,
    setUserInfoDialogOpen,
    affinityTarget,
    affinityDialogOpen,
    setAffinityDialogOpen,
  } = useUsageLogsContext()
  const { canManageScope, viewScope, setViewScope } = useLogsViewScope()

  const monthsQuery = useQuery({
    queryKey: ['log-archive-months'],
    queryFn: getLogArchiveMonths,
    enabled: isArchive,
  })
  const months = monthsQuery.data?.success ? (monthsQuery.data.data ?? []) : []
  const latestMonth = months[0]?.month
  const selectedMonthCount =
    months.find((month) => month.month === archiveMonth)?.count ?? 0

  useEffect(() => {
    if (!isArchive || archiveMonth || !latestMonth) return
    void navigate({
      to: '/usage-logs/$section',
      params: { section: 'archive' },
      search: {
        ...search,
        month: latestMonth,
        page: 1,
        startTime: undefined,
        endTime: undefined,
      },
      replace: true,
    })
  }, [isArchive, archiveMonth, latestMonth, navigate, search])

  const tabNavGroups = useMemo<NavGroup[]>(
    () => [
      {
        title: 'Task Logs',
        items: TASK_LOG_SECTIONS.map((section) => ({
          title: SECTION_META[section].titleKey,
          url: `/usage-logs/${section}`,
        })),
      },
    ],
    []
  )
  const filteredTabGroups = useSidebarConfig(tabNavGroups)
  const visibleSections = useMemo(
    () =>
      (filteredTabGroups[0]?.items ?? [])
        .map((item) => {
          if (!('url' in item) || typeof item.url !== 'string') return null
          return item.url.split('/').pop() ?? null
        })
        .filter((section): section is UsageLogsSectionId =>
          Boolean(section && isUsageLogsSectionId(section))
        ),
    [filteredTabGroups]
  )

  const handleSectionChange = useCallback(
    (section: string) => {
      void navigate({
        to: '/usage-logs/$section',
        params: { section: section as UsageLogsSectionId },
      })
    },
    [navigate]
  )

  const handleArchiveMonthChange = useCallback(
    (value: unknown) => {
      if (typeof value !== 'string') return
      void navigate({
        to: '/usage-logs/$section',
        params: { section: 'archive' },
        search: {
          ...search,
          month: value,
          page: 1,
          startTime: undefined,
          endTime: undefined,
        },
      })
    },
    [navigate, search]
  )

  const handleViewScopeChange = useCallback(
    (scope: string) => {
      if (scope === 'all' || scope === 'self') {
        setViewScope(scope as LogsViewScope)
      }
    },
    [setViewScope]
  )

  // Archive browsing is always the administrator-wide view.
  useEffect(() => {
    if (isArchive && viewScope !== 'all') {
      setViewScope('all')
    }
  }, [isArchive, viewScope, setViewScope])

  const pageMeta = SECTION_META[activeCategory]
  const showTaskSwitcher =
    (activeCategory === 'drawing' || activeCategory === 'task') &&
    visibleSections.length > 1

  const renderArchiveContent = () => {
    if (monthsQuery.isLoading || (months.length > 0 && !archiveMonth)) {
      return (
        <div className='text-muted-foreground text-sm'>{t('Loading...')}</div>
      )
    }
    if (months.length === 0) {
      return (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>{t('No archived logs yet')}</EmptyTitle>
            <EmptyDescription>
              {t(
                'Archive history logs in System Settings → Operations → Log Settings to move old entries into monthly backup tables.'
              )}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      )
    }
    return (
      <div className='flex h-full min-h-0 flex-col gap-4'>
        <div className='min-h-0 flex-1'>
          <UsageLogsTable logCategory='archive' />
        </div>
      </div>
    )
  }

  return (
    <>
      <SectionPageLayout fixedContent>
        <SectionPageLayout.Title>
          {t(pageMeta.titleKey)}
        </SectionPageLayout.Title>
        <SectionPageLayout.Actions>
          {isArchive ? (
            <Select
              value={archiveMonth}
              onValueChange={handleArchiveMonthChange}
            >
              <SelectTrigger className='w-52'>
                <span className='truncate'>
                  {archiveMonth
                    ? `${formatArchiveMonth(archiveMonth)} · ${selectedMonthCount.toLocaleString()}`
                    : t('Select a month')}
                </span>
              </SelectTrigger>
              <SelectContent alignItemWithTrigger={false}>
                {months.map((month) => (
                  <SelectItem key={month.month} value={month.month}>
                    {formatArchiveMonth(month.month)} ·{' '}
                    {month.count.toLocaleString()}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          ) : (
            canManageScope && (
              <Tabs value={viewScope} onValueChange={handleViewScopeChange}>
                <TabsList>
                  <TabsTrigger value='all'>{t('All')}</TabsTrigger>
                  <TabsTrigger value='self'>{t('Only Mine')}</TabsTrigger>
                </TabsList>
              </Tabs>
            )
          )}
        </SectionPageLayout.Actions>
        <SectionPageLayout.Content>
          {isArchive && renderArchiveContent()}
          {!isArchive && (
            <div className='flex h-full min-h-0 flex-col gap-4'>
              {showTaskSwitcher && (
                <Tabs value={activeCategory} onValueChange={handleSectionChange}>
                  <TabsList className='max-w-full flex-wrap justify-start group-data-horizontal/tabs:h-auto'>
                    {visibleSections.map((section) => (
                      <TabsTrigger key={section} value={section}>
                        {t(SECTION_META[section].titleKey)}
                      </TabsTrigger>
                    ))}
                  </TabsList>
                </Tabs>
              )}
              <div className='min-h-0 flex-1'>
                <UsageLogsTable logCategory={activeCategory} />
              </div>
            </div>
          )}
        </SectionPageLayout.Content>
      </SectionPageLayout>

      <UserInfoDialog
        userId={selectedUserId}
        open={userInfoDialogOpen}
        onOpenChange={setUserInfoDialogOpen}
      />

      <CacheStatsDialog
        open={affinityDialogOpen}
        onOpenChange={setAffinityDialogOpen}
        target={
          affinityTarget
            ? {
                rule_name: affinityTarget.rule_name || '',
                using_group:
                  affinityTarget.using_group ||
                  affinityTarget.selected_group ||
                  '',
                key_hint: affinityTarget.key_hint || '',
                key_fp: affinityTarget.key_fp || '',
              }
            : null
        }
      />
    </>
  )
}

export function UsageLogs() {
  return (
    <UsageLogsProvider>
      <UsageLogsContent />
    </UsageLogsProvider>
  )
}
