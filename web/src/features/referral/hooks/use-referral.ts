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
import i18next from 'i18next'
import { useCallback, useEffect, useState } from 'react'
import { toast } from 'sonner'

import { getSelf } from '@/lib/api'
import { handleServerError } from '@/lib/handle-server-error'
import {
  getServerMessage,
  requireServerSuccess,
} from '@/lib/server-error-message'

import { getReferralInfo, transferReferralQuota } from '../api'
import { generateReferralLink } from '../lib/referral'
import type { ReferralInfo, ReferralUser } from '../types'

const EMPTY_INFO: ReferralInfo = {
  aff_code: '',
  rebate_enabled: false,
  rebate_percent: 0,
  compliance_confirmed: true,
}

export function useReferral() {
  const [info, setInfo] = useState<ReferralInfo>(EMPTY_INFO)
  const [user, setUser] = useState<ReferralUser | null>(null)
  const [loading, setLoading] = useState(true)
  const [transferring, setTransferring] = useState(false)

  const refetch = useCallback(async () => {
    try {
      setLoading(true)
      const [infoResponse, selfResponse] = await Promise.all([
        getReferralInfo(),
        getSelf(),
      ])
      const resolved = requireServerSuccess(infoResponse)
      if (resolved.success && resolved.data) {
        setInfo({ ...EMPTY_INFO, ...resolved.data })
      }
      if (selfResponse?.success && selfResponse.data) {
        const data = selfResponse.data as Partial<ReferralUser>
        setUser({
          id: data.id ?? 0,
          username: data.username ?? '',
          aff_quota: data.aff_quota ?? 0,
          aff_history_quota: data.aff_history_quota ?? 0,
          aff_count: data.aff_count ?? 0,
        })
      }
    } catch (error) {
      handleServerError(error)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void refetch()
  }, [refetch])

  const transferQuota = useCallback(
    async (quota: number): Promise<boolean> => {
      try {
        setTransferring(true)
        const response = await transferReferralQuota(quota)
        if (response.success) {
          toast.success(
            getServerMessage(response) || i18next.t('Transfer successful')
          )
          await refetch()
          return true
        }
        handleServerError(response, i18next.t('Transfer failed'))
        return false
      } catch (error) {
        handleServerError(error, i18next.t('Transfer failed'))
        return false
      } finally {
        setTransferring(false)
      }
    },
    [refetch]
  )

  return {
    info,
    user,
    affiliateLink: generateReferralLink(info.aff_code),
    loading,
    transferring,
    transferQuota,
    refetch,
  }
}
