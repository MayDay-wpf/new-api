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
import {
  ArrowRightLeft,
  CreditCard,
  Percent,
  Share2,
  TrendingUp,
  UserPlus,
  Users,
  Wallet,
} from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { SectionPageLayout } from '@/components/layout'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { IconBadge, type IconBadgeTone } from '@/components/ui/icon-badge'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { formatQuota } from '@/lib/format'

import { TransferDialog } from './components/transfer-dialog'
import { useReferral } from './hooks/use-referral'

type StatItem = {
  label: string
  value: string
  description: string
  icon: typeof Wallet
  tone: IconBadgeTone
}

function formatPercentValue(value: number): string {
  const safeValue = Number.isFinite(value) ? value : 0
  return safeValue.toLocaleString(undefined, {
    maximumFractionDigits: 2,
  })
}

function formatPercent(value: number): string {
  return `${formatPercentValue(value)}%`
}

function StatCard(props: { item: StatItem }) {
  return (
    <div className='rounded-lg border p-3 sm:p-4'>
      <div className='flex items-center gap-2'>
        <IconBadge tone={props.item.tone} size='stat'>
          <props.item.icon />
        </IconBadge>
        <div className='text-muted-foreground truncate text-[11px] font-medium tracking-wider uppercase'>
          {props.item.label}
        </div>
      </div>
      <div className='text-foreground mt-2 font-mono text-xl font-semibold tracking-tight break-all tabular-nums sm:text-2xl'>
        {props.item.value}
      </div>
      <div className='text-muted-foreground mt-1 hidden text-xs sm:block'>
        {props.item.description}
      </div>
    </div>
  )
}

function RuleItem(props: { label: string; value: string }) {
  return (
    <div className='rounded-lg border p-3'>
      <div className='text-muted-foreground text-[11px] font-medium tracking-wider uppercase'>
        {props.label}
      </div>
      <div className='mt-1 text-sm font-semibold'>{props.value}</div>
    </div>
  )
}

export function Referral() {
  const { t } = useTranslation()
  const { info, user, affiliateLink, loading, transferring, transferQuota } =
    useReferral()
  const [transferDialogOpen, setTransferDialogOpen] = useState(false)

  const hasRewards = (user?.aff_quota ?? 0) > 0
  const percentValue = formatPercentValue(info.rebate_percent)
  const percentLabel = formatPercent(info.rebate_percent)
  const stats: StatItem[] = [
    {
      label: t('Available rebate'),
      value: formatQuota(user?.aff_quota ?? 0),
      description: t('Referral quota ready to transfer'),
      icon: Wallet,
      tone: 'success',
    },
    {
      label: t('Total rebate earned'),
      value: formatQuota(user?.aff_history_quota ?? 0),
      description: t('Accumulated from invited users'),
      icon: TrendingUp,
      tone: 'info',
    },
    {
      label: t('Invited users'),
      value: (user?.aff_count ?? 0).toLocaleString(),
      description: t('Users registered with your link'),
      icon: Users,
      tone: 'chart-4',
    },
  ]

  const handleTransfer = async (amount: number) => {
    const success = await transferQuota(amount)
    if (success) {
      setTransferDialogOpen(false)
    }
    return success
  }

  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>
          {t('Referral Program')}
        </SectionPageLayout.Title>
        <SectionPageLayout.Content>
          <div className='mx-auto flex w-full max-w-5xl flex-col gap-4 sm:gap-5'>
            {!loading && !info.compliance_confirmed ? (
              <Alert variant='destructive'>
                <AlertDescription>
                  {t(
                    'Referral rewards are locked until the administrator confirms compliance terms in Payment Gateway settings.'
                  )}
                </AlertDescription>
              </Alert>
            ) : null}

            <Card data-card-hover='false'>
              <CardContent className='space-y-4 p-4 sm:p-5'>
                <div className='flex items-start gap-3'>
                  <IconBadge tone='chart-3' size='title'>
                    <Share2 />
                  </IconBadge>
                  <div className='min-w-0'>
                    <h2 className='text-base font-semibold'>
                      {t('Referral Program')}
                    </h2>
                    <p className='text-muted-foreground mt-1 text-sm'>
                      {t(
                        'Invite users with your referral link. Rebates are credited to your referral balance after an invited user completes a top-up.'
                      )}
                    </p>
                  </div>
                </div>

                <div className='space-y-2'>
                  <div className='text-muted-foreground text-xs font-medium'>
                    {t('Your Referral Link')}
                  </div>
                  <div className='flex items-center gap-2'>
                    <Input
                      value={affiliateLink}
                      readOnly
                      className='border-muted bg-muted/30 h-9 min-w-0 flex-1 font-mono text-xs'
                    />
                    <CopyButton
                      value={affiliateLink}
                      variant='outline'
                      className='size-9 shrink-0'
                      iconClassName='size-4'
                      tooltip={t('Copy referral link')}
                      aria-label={t('Copy referral link')}
                    />
                    {hasRewards ? (
                      <Button
                        onClick={() => setTransferDialogOpen(true)}
                        disabled={!info.compliance_confirmed}
                        className='h-9 shrink-0 px-3'
                        size='sm'
                      >
                        {t('Transfer to Balance')}
                      </Button>
                    ) : null}
                  </div>
                </div>
              </CardContent>
            </Card>

            <div className='grid gap-3 sm:grid-cols-3'>
              {loading
                ? ['balance', 'earned', 'invited'].map((key) => (
                    <div key={key} className='rounded-lg border p-3 sm:p-4'>
                      <Skeleton className='h-4 w-24' />
                      <Skeleton className='mt-3 h-7 w-28' />
                      <Skeleton className='mt-2 h-3 w-full' />
                    </div>
                  ))
                : stats.map((item) => (
                    <StatCard key={item.label} item={item} />
                  ))}
            </div>

            <Card data-card-hover='false'>
              <CardHeader className='border-b p-4 !pb-3 sm:p-5 sm:!pb-3'>
                <CardTitle className='text-base'>
                  {t('Program rules')}
                </CardTitle>
              </CardHeader>
              <CardContent className='space-y-4 p-4 sm:p-5'>
                <div className='grid gap-3 sm:grid-cols-3'>
                  <RuleItem
                    label={t('Rebate percentage')}
                    value={percentLabel}
                  />
                  <RuleItem
                    label={t('Enable compounding')}
                    value={info.rebate_enabled ? t('Enabled') : t('Disabled')}
                  />
                  <RuleItem
                    label={t('Reward destination')}
                    value={t('Referral balance')}
                  />
                </div>
                <p className='text-muted-foreground text-sm'>
                  {info.rebate_enabled
                    ? t(
                        'Each successful top-up by a user you invited credits {{percent}}% of the top-up amount to your referral balance. You can transfer rewards to your main balance at any time.',
                        { percent: percentValue }
                      )
                    : t(
                        'The referral rebate is currently disabled by the administrator.'
                      )}
                </p>
              </CardContent>
            </Card>

            <Card data-card-hover='false'>
              <CardHeader className='border-b p-4 !pb-3 sm:p-5 sm:!pb-3'>
                <CardTitle className='text-base'>{t('How it works')}</CardTitle>
              </CardHeader>
              <CardContent className='grid gap-3 p-4 sm:grid-cols-3 sm:p-5'>
                {[
                  {
                    title: t('Share your referral link'),
                    icon: UserPlus,
                  },
                  {
                    title: t('An invited user completes a top-up'),
                    icon: CreditCard,
                  },
                  {
                    title: t(
                      'You receive {{percent}}% of the top-up amount in your referral balance',
                      { percent: percentValue }
                    ),
                    icon: ArrowRightLeft,
                  },
                ].map((step, index) => (
                  <div key={step.title} className='flex items-start gap-3'>
                    <IconBadge tone='neutral' size='sm'>
                      <step.icon />
                    </IconBadge>
                    <div className='min-w-0'>
                      <div className='text-muted-foreground text-[11px] font-medium tracking-wider uppercase'>
                        {index + 1}
                      </div>
                      <div className='mt-0.5 text-sm'>{step.title}</div>
                    </div>
                  </div>
                ))}
              </CardContent>
            </Card>

            <Card data-card-hover='false' className='bg-muted/20'>
              <CardContent className='flex items-start gap-3 p-4 sm:p-5'>
                <IconBadge tone='info' size='sm'>
                  <Percent />
                </IconBadge>
                <p className='text-muted-foreground text-xs sm:text-sm'>
                  {t(
                    'Referral rebates are calculated from the quota credited by the invited user’s top-up and stay in your referral balance until you transfer them.'
                  )}
                </p>
              </CardContent>
            </Card>
          </div>
        </SectionPageLayout.Content>
      </SectionPageLayout>

      <TransferDialog
        open={transferDialogOpen}
        onOpenChange={setTransferDialogOpen}
        onConfirm={handleTransfer}
        availableQuota={user?.aff_quota ?? 0}
        transferring={transferring}
      />
    </>
  )
}
