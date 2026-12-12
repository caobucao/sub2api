export type ReferralPeriod =
  | 'week'
  | 'month'
  | 'quarter'
  | 'year'
  | 'last7'
  | 'last30'
  | 'last90'
  | 'last365'
  | 'custom'

export interface DateRange {
  startDate: string
  endDate: string
}

function formatDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function startOfWeek(date: Date): Date {
  const result = new Date(date.getFullYear(), date.getMonth(), date.getDate())
  const weekday = result.getDay() || 7
  result.setDate(result.getDate() - weekday + 1)
  return result
}

export function getReferralDateRange(period: Exclude<ReferralPeriod, 'custom'>, now = new Date()): DateRange {
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  let start = new Date(today)

  switch (period) {
    case 'week':
      start = startOfWeek(today)
      break
    case 'month':
      start = new Date(today.getFullYear(), today.getMonth(), 1)
      break
    case 'quarter':
      start = new Date(today.getFullYear(), Math.floor(today.getMonth() / 3) * 3, 1)
      break
    case 'year':
      start = new Date(today.getFullYear(), 0, 1)
      break
    case 'last7':
      start.setDate(start.getDate() - 6)
      break
    case 'last30':
      start.setDate(start.getDate() - 29)
      break
    case 'last90':
      start.setDate(start.getDate() - 89)
      break
    case 'last365':
      start.setDate(start.getDate() - 364)
      break
  }

  return { startDate: formatDate(start), endDate: formatDate(today) }
}

export function formatReferralMoney(value: number | null | undefined): string {
  const amount = Number(value ?? 0)
  if (!Number.isFinite(amount)) return '$0.00'
  const abs = Math.abs(amount)
  const digits = abs > 0 && abs < 0.01 ? 4 : 2
  return `$${amount.toLocaleString('en-US', {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  })}`
}

export function formatReferralTokens(value: number | null | undefined): string {
  const amount = Number(value ?? 0)
  if (!Number.isFinite(amount)) return '0'
  if (amount >= 1_000_000_000) return `${trimNumber(amount / 1_000_000_000)}B`
  if (amount >= 1_000_000) return `${trimNumber(amount / 1_000_000)}M`
  if (amount >= 1_000) return `${trimNumber(amount / 1_000)}K`
  return Math.round(amount).toLocaleString('en-US')
}

function trimNumber(value: number): string {
  return value.toLocaleString('en-US', { maximumFractionDigits: 2 })
}
