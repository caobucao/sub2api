/**
 * Admin lottery activity API endpoints.
 */

import { apiClient } from '../client'
import type { BasePaginationResponse, FetchOptions } from '@/types'

export type LotteryActivityStatus = 'draft' | 'active' | 'paused' | 'closed'
export type LotteryPrizeKind = 'balance' | 'no_prize'
export type LotteryDrawSource = 'free' | 'redeem_code'

export interface LotteryActivity {
  id: number
  slug: string
  name: string
  activity_url: string
  description: string
  status: LotteryActivityStatus
  starts_at: string
  ends_at: string
  min_redeem_value: string
  free_prize_max_value: string
  created_at: string
  updated_at: string
}

export interface LotteryPrize {
  id: number
  activity_id: number
  name: string
  kind: LotteryPrizeKind
  value: string
  weight: number
  sort_order: number
  enabled: boolean
  stock_total: number
  awarded: number
  available: number
}

export interface LotteryActivityDetail {
  activity: LotteryActivity
  prizes: LotteryPrize[]
}

export interface LotteryDrawRecord {
  id: number
  activity_id: number
  user_id: number
  source: LotteryDrawSource
  source_redeem_total?: string | null
  source_redeem_threshold?: string | null
  source_redeem_draw_number?: number | null
  prize_id: number
  prize_kind: LotteryPrizeKind
  prize_name: string
  prize_value: string
  created_at: string
}

export interface LotteryAdminDrawRecord extends LotteryDrawRecord {
  email: string
  username: string
}

export interface LotteryActivityRequest {
  slug: string
  name: string
  activity_url?: string
  description: string
  starts_at: string
  ends_at: string
  min_redeem_value: string
  free_prize_max_value: string
}

export interface LotteryPrizeRequest {
  name: string
  kind: LotteryPrizeKind
  value: string
  weight: number
  sort_order: number
  enabled: boolean
  stock_total: number
}

export async function list(
  page = 1,
  pageSize = 20,
  options?: FetchOptions
): Promise<BasePaginationResponse<LotteryActivity>> {
  const { data } = await apiClient.get<BasePaginationResponse<LotteryActivity>>('/admin/lotteries', {
    params: { page, page_size: pageSize },
    signal: options?.signal
  })
  return data
}

export async function getById(id: number, options?: FetchOptions): Promise<LotteryActivityDetail> {
  const { data } = await apiClient.get<LotteryActivityDetail>(`/admin/lotteries/${id}`, { signal: options?.signal })
  return data
}

export async function create(request: LotteryActivityRequest): Promise<LotteryActivity> {
  const { data } = await apiClient.post<LotteryActivity>('/admin/lotteries', request)
  return data
}

export async function update(id: number, request: LotteryActivityRequest): Promise<LotteryActivity> {
  const { data } = await apiClient.put<LotteryActivity>(`/admin/lotteries/${id}`, request)
  return data
}

export async function setStatus(id: number, status: Exclude<LotteryActivityStatus, 'draft'>): Promise<LotteryActivity> {
  const { data } = await apiClient.put<LotteryActivity>(`/admin/lotteries/${id}/status`, { status })
  return data
}

export async function createPrize(activityId: number, request: LotteryPrizeRequest): Promise<LotteryPrize> {
  const { data } = await apiClient.post<LotteryPrize>(`/admin/lotteries/${activityId}/prizes`, request)
  return data
}

export async function updatePrize(
  activityId: number,
  prizeId: number,
  request: LotteryPrizeRequest
): Promise<LotteryPrize> {
  const { data } = await apiClient.put<LotteryPrize>(
    `/admin/lotteries/${activityId}/prizes/${prizeId}`,
    request
  )
  return data
}

export async function listDraws(
  activityId: number,
  page = 1,
  pageSize = 20,
  options?: FetchOptions & { userId?: string }
): Promise<BasePaginationResponse<LotteryAdminDrawRecord>> {
  const { data } = await apiClient.get<BasePaginationResponse<LotteryAdminDrawRecord>>(
    `/admin/lotteries/${activityId}/draws`,
    {
      params: { page, page_size: pageSize, user_id: options?.userId },
      signal: options?.signal
    }
  )
  return data
}

const lotteryAPI = {
  list,
  getById,
  create,
  update,
  setStatus,
  createPrize,
  updatePrize,
  listDraws
}

export default lotteryAPI
