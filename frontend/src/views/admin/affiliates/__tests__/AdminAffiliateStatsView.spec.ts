import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const { getAffiliateStats, getAffiliateInvitees, showError, showSuccess } = vi.hoisted(() => ({
  getAffiliateStats: vi.fn(),
  getAffiliateInvitees: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api/admin/affiliates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api/admin/affiliates')>()),
  getAffiliateStats,
  getAffiliateInvitees,
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess }) }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

import AdminAffiliateStatsView from '../AdminAffiliateStatsView.vue'

const inviter = {
  inviter_id: 9, email: 'inviter@example.com', username: 'partner', aff_code: 'PARTNER9',
  total_invited: 3, active_users: 2, requests: 40, input_tokens: 1000, output_tokens: 500,
  cache_tokens: 100, total_tokens: 1600, total_cost: 20, actual_cost: 12.5,
  account_cost: 9.2, period_recharge: 30, period_rebate: 2.4, last_active_at: '2026-12-12T08:00:00Z',
}

function mountView() {
  return mount(AdminAffiliateStatsView, {
    global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true, Teleport: true } },
  })
}

describe('AdminAffiliateStatsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getAffiliateStats.mockResolvedValue({
      totals: {
        inviter_count: 1, invited_users: 3, active_users: 2, requests: 40,
        input_tokens: 1000, output_tokens: 500, cache_tokens: 100, total_tokens: 1600,
        total_cost: 20, actual_cost: 12.5, account_cost: 9.2, period_recharge: 30, period_rebate: 2.4,
      },
      inviters: [inviter],
      ranking: [inviter],
      trend: [{ date: '2026-12-12', requests: 40, total_tokens: 1600, total_cost: 20, actual_cost: 12.5, rebate: 2.4 }],
    })
    getAffiliateInvitees.mockResolvedValue([{
      invitee_id: 11, email: 'invitee@example.com', username: 'customer', invited_at: '2026-12-01T00:00:00Z',
      requests: 40, input_tokens: 1000, output_tokens: 500, cache_tokens: 100, total_tokens: 1600,
      total_cost: 20, actual_cost: 12.5, account_cost: 9.2, period_recharge: 30, period_rebate: 2.4,
    }])
  })

  it('renders inviter code, usage and period rebate', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('partner')
    expect(wrapper.text()).toContain('PARTNER9')
    expect(wrapper.text()).toContain('$2.40')
    expect(wrapper.text()).toContain('1.6K')
  })

  it('loads invitee details with rebate contribution', async () => {
    const wrapper = mountView()
    await flushPromises()
    const button = wrapper.findAll('button').find(item => item.text().includes('admin.affiliateStats.viewCustomers'))
    expect(button).toBeTruthy()
    await button!.trigger('click')
    await flushPromises()
    expect(getAffiliateInvitees).toHaveBeenCalledWith(expect.objectContaining({ inviter_id: 9 }))
    expect(wrapper.text()).toContain('invitee@example.com')
  })
})
