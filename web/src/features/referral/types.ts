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

export interface ReferralInfo {
  /** The current user's invitation code */
  aff_code: string
  /** Whether top-up rebates are enabled and compliance-confirmed */
  rebate_enabled: boolean
  /** Percentage of an invited user's top-up credited to the inviter */
  rebate_percent: number
  /** Whether the administrator confirmed payment compliance terms */
  compliance_confirmed: boolean
}

export interface ReferralUser {
  id: number
  username: string
  /** Referral balance available to transfer */
  aff_quota: number
  /** Total referral quota earned (historical) */
  aff_history_quota: number
  /** Number of invited users */
  aff_count: number
}

export interface ReferralInfoResponse {
  success?: boolean
  message?: string
  data?: ReferralInfo
}

export interface ReferralUserResponse {
  success?: boolean
  message?: string
  data?: ReferralUser
}

export interface ReferralTransferResponse {
  success?: boolean
  message?: string
  data?: unknown
}
