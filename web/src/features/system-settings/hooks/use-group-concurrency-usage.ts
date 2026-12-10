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
import { useEffect, useState } from 'react'

import { requireServerSuccess } from '@/lib/server-error-message'

import { getGroupConcurrencyUsage } from '../api'
import type { GroupConcurrencyUsageEntry } from '../types'

const GROUP_CONCURRENCY_REFRESH_MS = 2000

type GroupConcurrencyUsageState = {
  usage: GroupConcurrencyUsageEntry[]
  limits: Record<string, number>
  isLoading: boolean
  isError: boolean
}

const initialState: GroupConcurrencyUsageState = {
  usage: [],
  limits: {},
  isLoading: true,
  isError: false,
}

export function useGroupConcurrencyUsage(
  refreshIntervalMs = GROUP_CONCURRENCY_REFRESH_MS
) {
  const [state, setState] = useState<GroupConcurrencyUsageState>(initialState)

  useEffect(() => {
    let cancelled = false
    let inFlight = false

    const load = async () => {
      if (inFlight) return
      inFlight = true
      try {
        const response = requireServerSuccess(await getGroupConcurrencyUsage())
        if (cancelled) return
        setState({
          usage: response.data?.usage ?? [],
          limits: response.data?.limits ?? {},
          isLoading: false,
          isError: false,
        })
      } catch {
        if (cancelled) return
        setState((current) => ({
          ...current,
          isLoading: false,
          isError: true,
        }))
      } finally {
        inFlight = false
      }
    }

    void load()
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'hidden') return
      void load()
    }, refreshIntervalMs)
    const handleVisibilityChange = () => {
      if (document.visibilityState === 'visible') {
        void load()
      }
    }
    document.addEventListener('visibilitychange', handleVisibilityChange)

    return () => {
      cancelled = true
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', handleVisibilityChange)
    }
  }, [refreshIntervalMs])

  return state
}
