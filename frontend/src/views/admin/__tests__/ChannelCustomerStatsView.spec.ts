import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const { getReferralStats, getReferralUsers, showError, showSuccess } = vi.hoisted(() => ({
  getReferralStats: vi.fn(),
  getReferralUsers: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api/admin/usage', () => ({
  getReferralStats,
  getReferralUsers,
  adminUsageAPI: {},
  default: {},
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError, showSuccess }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const channel = {
  note: '张经理', unassigned: false, user_count: 2, requests: 32,
  input_tokens: 1000, output_tokens: 500, cache_tokens: 100, total_tokens: 1600,
  total_cost: 12.5, actual_cost: 8.25, account_cost: 6.1,
  last_active_at: '2026-12-12T08:00:00Z',
}

function mountView() {
  return mount(ChannelCustomerStatsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        Icon: true,
        Teleport: true,
      },
    },
  })
}

import ChannelCustomerStatsView from '../ChannelCustomerStatsView.vue'

describe('ChannelCustomerStatsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getReferralStats.mockResolvedValue({
      totals: {
        channel_count: 1, active_users: 2, requests: 32,
        input_tokens: 1000, output_tokens: 500, cache_tokens: 100, total_tokens: 1600,
        total_cost: 12.5, actual_cost: 8.25, account_cost: 6.1,
      },
      channels: [channel],
      ranking: [channel],
      trend: [{ date: '2026-12-12', requests: 32, total_tokens: 1600, total_cost: 12.5, actual_cost: 8.25 }],
    })
    getReferralUsers.mockResolvedValue([{
      user_id: 7, email: 'customer@example.com', username: 'customer', notes: '张经理',
      requests: 32, input_tokens: 1000, output_tokens: 500, cache_tokens: 100, total_tokens: 1600,
      total_cost: 12.5, actual_cost: 8.25, account_cost: 6.1,
    }])
  })

  it('renders totals, channel group and ranking from API', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(getReferralStats).toHaveBeenCalledWith(expect.objectContaining({
      start_date: expect.any(String), end_date: expect.any(String), timezone: expect.any(String),
    }))
    expect(wrapper.text()).toContain('张经理')
    expect(wrapper.text()).toContain('$8.25')
    expect(wrapper.text()).toContain('1.6K')
    expect(wrapper.text()).toContain('admin.referralStats.tableTitle')
  })

  it('loads customer details when viewing a channel', async () => {
    const wrapper = mountView()
    await flushPromises()
    const button = wrapper.findAll('button').find(item => item.text().includes('admin.referralStats.viewCustomers'))
    expect(button).toBeTruthy()
    await button!.trigger('click')
    await flushPromises()

    expect(getReferralUsers).toHaveBeenCalledWith(expect.objectContaining({ note: '张经理' }))
    expect(wrapper.text()).toContain('customer@example.com')
  })
})
