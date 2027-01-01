import type { LotteryActivity, LotteryActivityStatus } from '@/api/admin/lottery'

type ActivityState = LotteryActivityStatus | 'upcoming' | 'ended'

export function lotteryActivityState(activity: LotteryActivity, now: number): ActivityState {
  if (activity.status === 'draft' || activity.status === 'closed') return activity.status
  if (now >= Date.parse(activity.ends_at)) return 'ended'
  if (activity.status === 'active' && now < Date.parse(activity.starts_at)) return 'upcoming'
  return activity.status
}

export const lotteryStatusBadge: Record<ActivityState, string> = {
  draft: 'badge-gray',
  upcoming: 'badge-primary',
  active: 'badge-success',
  paused: 'badge-warning',
  ended: 'badge-gray',
  closed: 'badge-gray'
}

export const lotteryAmountPattern = '[0-9]{1,12}([.][0-9]{1,8})?|[.][0-9]{1,8}'
const lotteryAmountRE = new RegExp('^(?:' + lotteryAmountPattern + ')$')

export function isLotteryAmount(value: string, allowZero: boolean): boolean {
  return lotteryAmountRE.test(value) && (allowZero || /[1-9]/.test(value))
}

export function formatLotteryAmount(value: string): string {
  const [whole, fractional = ''] = value.split('.')
  return '$' + (whole || '0') + '.' + fractional.padEnd(2, '0')
}

export function fitsFreePrizeLimit(value: string, limit: string): boolean {
  const toUnits = (amount: string) => {
    const [whole, fractional = ''] = amount.split('.')
    return BigInt(whole + fractional.padEnd(8, '0'))
  }
  return toUnits(value) <= toUnits(limit)
}
