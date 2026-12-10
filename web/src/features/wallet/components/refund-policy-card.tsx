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
import { AlertTriangle, ScrollText } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { TitledCard } from '@/components/ui/titled-card'

const IMPORTANT_RULES =
  'Refunds are all-or-nothing: the balance and every subscription must be refunded together, and partial refunds are not supported. Once the refund is completed, the KFC account on this site will be banned.'

const SECTIONS = [
  {
    title: 'Failed or duplicate payments',
    body: 'If you were charged but the balance was not credited, or you were charged twice, submit a ticket with the order number and payment receipt. After verification, the excess amount will be returned to the receiving account you provide.',
  },
  {
    title: 'Balance top-ups',
    body: 'Top-up quota is credited immediately after payment. The remaining balance can be refunded without giving a reason.',
  },
  {
    title: 'Subscription plans',
    body: 'All subscriptions are refunded pro rata by day. Any partial day counts as a full day.',
  },
  {
    title: 'Non-refundable items',
    body: 'Consumed quota, used coupons and redemption codes cannot be refunded, and neither can promotional bonus credits. Bonus credits are counted first: for example, if you top up 10 and receive 5 bonus, using 5 still allows a full refund of the 10 you paid.',
  },
  {
    title: 'Processing time',
    body: 'Once approved, the refund is transferred to the receiving account you provided (WeChat Pay or Alipay) within 3–7 business days. The exact arrival time depends on the payment provider.',
  },
  {
    title: 'How to request a refund',
    body: 'Find the order number in Order History, then submit a ticket with the payment receipt and your receiving account (WeChat Pay or Alipay).',
  },
]

export function RefundPolicyCard() {
  const { t } = useTranslation()

  return (
    <TitledCard
      title={t('Refund Policy')}
      description={t('How top-up and subscription refunds are handled')}
      icon={<ScrollText className='h-4 w-4' />}
      iconTone='info'
      disableHoverEffect
      contentClassName='space-y-4'
    >
      <div className='border-destructive/30 bg-destructive/5 flex gap-3 rounded-lg border p-3 sm:p-4'>
        <AlertTriangle className='text-destructive mt-0.5 size-4 shrink-0' />
        <div className='min-w-0 space-y-1'>
          <h3 className='text-destructive text-sm font-semibold'>
            {t('Important rules')}
          </h3>
          <p className='text-sm leading-relaxed break-words'>
            {t(IMPORTANT_RULES)}
          </p>
        </div>
      </div>
      <ol className='space-y-3.5'>
        {SECTIONS.map((section, index) => (
          <li key={section.title} className='flex gap-3'>
            <span className='bg-muted text-muted-foreground mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full text-[11px] font-semibold tabular-nums'>
              {index + 1}
            </span>
            <div className='min-w-0 space-y-1'>
              <h3 className='text-sm font-semibold'>{t(section.title)}</h3>
              <p className='text-muted-foreground text-sm leading-relaxed break-words'>
                {t(section.body)}
              </p>
            </div>
          </li>
        ))}
      </ol>
      <p className='text-muted-foreground border-t pt-3 text-xs'>
        {t(
          "This policy is a general summary. The final result is subject to the payment channel's rules and the ticket handling result."
        )}
      </p>
    </TitledCard>
  )
}
