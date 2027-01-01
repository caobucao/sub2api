import { apiClient } from './client'

export const lotteryEntryChanged = Symbol('lottery-entry-changed')

export interface LotteryEntry {
  slug: string
  name: string
  activity_url: string
}

export async function getCurrentLotteryEntry(signal: AbortSignal): Promise<LotteryEntry | null> {
  const { data } = await apiClient.get<LotteryEntry | null>('/lotteries', { signal })
  return data
}
