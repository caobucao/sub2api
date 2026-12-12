import { describe, expect, it } from 'vitest'
import { formatReferralMoney, formatReferralTokens, getReferralDateRange } from '../referralStats'

describe('referralStats date ranges', () => {
  const now = new Date(2026, 11, 12, 18, 30) // Saturday, 2026-12-12

  it.each([
    ['week', '2026-12-07', '2026-12-12'],
    ['month', '2026-12-01', '2026-12-12'],
    ['quarter', '2026-10-01', '2026-12-12'],
    ['year', '2026-01-01', '2026-12-12'],
    ['last7', '2026-12-06', '2026-12-12'],
    ['last30', '2026-11-13', '2026-12-12'],
    ['last90', '2026-09-14', '2026-12-12'],
    ['last365', '2025-12-13', '2026-12-12'],
  ] as const)('%s returns inclusive calendar dates', (period, startDate, endDate) => {
    expect(getReferralDateRange(period, now)).toEqual({ startDate, endDate })
  })
})

describe('referralStats formatting', () => {
  it('formats USD amounts and compact token counts', () => {
    expect(formatReferralMoney(12684.2)).toBe('$12,684.20')
    expect(formatReferralMoney(0.0034)).toBe('$0.0034')
    expect(formatReferralTokens(38_420_000_000)).toBe('38.42B')
    expect(formatReferralTokens(906_400_000)).toBe('906.4M')
  })
})
