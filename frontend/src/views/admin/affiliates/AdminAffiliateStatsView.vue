<template>
  <AppLayout>
    <div class="mx-auto max-w-[1500px] space-y-4 px-4 py-5 sm:px-6 lg:px-7">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">
            {{ t('admin.affiliateStats.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('admin.affiliateStats.description') }}
          </p>
        </div>
        <button type="button" class="btn btn-secondary" :disabled="exporting || loading" @click="exportReport">
          <Icon name="download" size="sm" />
          {{ t('admin.affiliateStats.export') }}
        </button>
      </div>

      <section class="card p-4">
        <div class="flex flex-wrap items-end gap-3">
          <label class="grid gap-1.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.referralStats.period') }}
            <select v-model="period" class="input min-w-[150px]" @change="onPeriodChange">
              <option value="week">{{ t('admin.referralStats.periods.week') }}</option>
              <option value="month">{{ t('admin.referralStats.periods.month') }}</option>
              <option value="quarter">{{ t('admin.referralStats.periods.quarter') }}</option>
              <option value="year">{{ t('admin.referralStats.periods.year') }}</option>
              <option value="last7">{{ t('admin.referralStats.periods.last7') }}</option>
              <option value="last30">{{ t('admin.referralStats.periods.last30') }}</option>
              <option value="last90">{{ t('admin.referralStats.periods.last90') }}</option>
              <option value="last365">{{ t('admin.referralStats.periods.last365') }}</option>
              <option value="custom">{{ t('admin.referralStats.periods.custom') }}</option>
            </select>
          </label>
          <label class="grid gap-1.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.referralStats.startDate') }}
            <input v-model="startDate" type="date" class="input min-w-[145px]" @change="markCustom" />
          </label>
          <label class="grid gap-1.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.referralStats.endDate') }}
            <input v-model="endDate" type="date" class="input min-w-[145px]" @change="markCustom" />
          </label>
          <label class="grid min-w-[260px] flex-1 gap-1.5 text-xs text-gray-500 dark:text-dark-400 sm:max-w-md">
            {{ t('common.search') }}
            <input
              v-model="keyword"
              type="search"
              class="input"
              :placeholder="t('admin.affiliateStats.searchPlaceholder')"
              @keyup.enter="applyFilters"
            />
          </label>
          <button type="button" class="btn btn-primary" :disabled="loading" @click="applyFilters">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
            {{ t('admin.referralStats.query') }}
          </button>
          <button type="button" class="btn btn-secondary" @click="resetFilters">
            {{ t('admin.referralStats.reset') }}
          </button>
          <span class="ml-auto hidden pb-2 text-xs text-gray-400 lg:inline">
            {{ t('admin.referralStats.timezone') }}: {{ timezone }}
          </span>
        </div>
      </section>

      <section class="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.affiliateStats.inviterCount') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ totals.inviter_count }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.affiliateStats.invitedUsers') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatNumber(totals.invited_users) }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.affiliateStats.activeUsers') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatNumber(totals.active_users) }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.affiliateStats.requests') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatNumber(totals.requests) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">{{ formatTokens(totals.total_tokens) }} Tokens</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.affiliateStats.actualCost') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatMoney(totals.actual_cost) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">{{ t('admin.affiliateStats.standardCost') }} {{ formatMoney(totals.total_cost) }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.affiliateStats.periodRebate') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-emerald-600 dark:text-emerald-400">{{ formatMoney(totals.period_rebate) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">action = accrue</p>
        </div>
      </section>

      <section class="grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1.65fr)_minmax(280px,.85fr)]">
        <div class="card overflow-hidden">
          <div class="flex flex-wrap items-center justify-between gap-2 px-5 pb-1 pt-4">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.affiliateStats.trendTitle') }}</h2>
            <div class="flex rounded-lg bg-gray-100 p-0.5 text-[11px] dark:bg-dark-700">
              <button type="button" :class="trendMetric === 'usage' ? 'bg-white text-primary-600 shadow-sm dark:bg-dark-600' : 'text-gray-500'" class="rounded-md px-2.5 py-1" @click="trendMetric = 'usage'">
                {{ t('admin.affiliateStats.usageTrend') }}
              </button>
              <button type="button" :class="trendMetric === 'rebate' ? 'bg-white text-emerald-600 shadow-sm dark:bg-dark-600' : 'text-gray-500'" class="rounded-md px-2.5 py-1" @click="trendMetric = 'rebate'">
                {{ t('admin.affiliateStats.rebateTrend') }}
              </button>
            </div>
          </div>
          <div v-if="trend.length" class="px-3 pb-3">
            <svg viewBox="0 0 720 220" class="h-[210px] w-full" role="img" :aria-label="t('admin.affiliateStats.trendTitle')">
              <g stroke="currentColor" class="text-gray-100 dark:text-dark-700">
                <path v-for="tick in chart.ticks" :key="tick.y" :d="`M42 ${tick.y}H704`" />
              </g>
              <g class="fill-gray-400 text-[10px]">
                <text v-for="tick in chart.ticks" :key="`label-${tick.y}`" x="34" :y="tick.y + 3" text-anchor="end">{{ tick.label }}</text>
              </g>
              <path :d="chart.areaPath" :fill="trendMetric === 'rebate' ? 'rgba(16,185,129,.10)' : 'rgba(139,92,246,.10)'" />
              <path v-if="trendMetric === 'usage'" :d="chart.secondaryPath" fill="none" stroke="#14b8a6" stroke-width="2" stroke-dasharray="5 5" />
              <path :d="chart.primaryPath" fill="none" :stroke="trendMetric === 'rebate' ? '#10b981' : '#8b5cf6'" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" />
              <circle
                v-for="(point, index) in chart.points"
                :key="`point-${index}`"
                :cx="point.x"
                :cy="point.y"
                r="3.2"
                fill="#fff"
                :stroke="trendMetric === 'rebate' ? '#10b981' : '#8b5cf6'"
                stroke-width="2"
              >
                <title>{{ point.date }} · {{ formatMoney(point.value) }}</title>
              </circle>
              <text x="42" y="211" class="fill-gray-400 text-[10px]">{{ trend[0]?.date }}</text>
              <text x="704" y="211" text-anchor="end" class="fill-gray-400 text-[10px]">{{ trend[trend.length - 1]?.date }}</text>
            </svg>
          </div>
          <div v-else class="grid h-[210px] place-items-center text-sm text-gray-400">{{ t('admin.affiliateStats.noData') }}</div>
        </div>

        <div class="card p-4">
          <div class="mb-2 flex items-center justify-between gap-2">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.affiliateStats.rankingTitle') }}</h2>
            <select v-model="rankMetric" class="rounded-md border border-gray-200 bg-white px-2 py-1 text-[10px] text-gray-500 dark:border-dark-600 dark:bg-dark-700 dark:text-dark-300" :aria-label="t('admin.affiliateStats.rankingSub')">
              <option value="actual">{{ t('admin.affiliateStats.byActualCost') }}</option>
              <option value="recharge">{{ t('admin.affiliateStats.byRecharge') }}</option>
              <option value="rebate">{{ t('admin.affiliateStats.byRebate') }}</option>
            </select>
          </div>
          <div v-if="ranking.length">
            <div v-for="(inviter, index) in ranking" :key="inviter.inviter_id" class="flex items-center gap-3 border-b border-gray-100 py-2.5 last:border-0 dark:border-dark-700">
              <span class="grid h-6 w-6 shrink-0 place-items-center rounded-md bg-primary-50 text-[10px] font-bold text-primary-600 dark:bg-primary-900/30 dark:text-primary-300">{{ index + 1 }}</span>
              <div class="min-w-0 flex-1">
                <p class="truncate text-xs font-semibold text-gray-800 dark:text-gray-100">{{ inviterName(inviter) }}</p>
                <p class="text-[10px] text-gray-400">{{ t('admin.affiliateStats.customerCount', { count: inviter.active_users, total: inviter.total_invited }) }}</p>
              </div>
              <strong class="font-mono text-xs font-semibold" :class="rankMetric === 'actual' ? 'text-gray-800 dark:text-gray-100' : 'text-emerald-600 dark:text-emerald-400'">
                {{ formatMoney(rankValue(inviter)) }}
              </strong>
            </div>
          </div>
          <p v-else class="py-12 text-center text-sm text-gray-400">{{ t('admin.affiliateStats.noData') }}</p>
        </div>
      </section>

      <section class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
          <div>
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.affiliateStats.tableTitle') }}</h2>
            <p class="mt-0.5 text-[11px] text-gray-400">{{ t('admin.affiliateStats.tableHint') }}</p>
          </div>
          <span class="text-xs text-gray-400">{{ inviters.length }}</span>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[1280px] border-collapse text-sm">
            <thead>
              <tr class="bg-gray-50 text-left text-[11px] text-gray-500 dark:bg-dark-700/50 dark:text-dark-300">
                <th class="px-4 py-3 font-medium">{{ t('admin.affiliateStats.inviter') }}</th>
                <th class="px-3 py-3 font-medium">{{ t('admin.affiliateStats.affCode') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.totalInvited') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.activeCustomers') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.requests') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.tokens') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.standardCostColumn') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.actualCostColumn') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.accountCost') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.rechargeColumn') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.rebateColumn') }}</th>
                <th class="px-3 py-3 font-medium">{{ t('admin.affiliateStats.lastActive') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.affiliateStats.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="inviter in pagedInviters" :key="inviter.inviter_id" class="border-t border-gray-100 dark:border-dark-700">
                <td class="px-4 py-3">
                  <div class="flex items-center gap-2.5">
                    <span class="grid h-8 w-8 place-items-center rounded-lg bg-primary-50 text-xs font-bold text-primary-600 dark:bg-primary-900/30 dark:text-primary-300">{{ inviterInitial(inviter) }}</span>
                    <div class="min-w-0">
                      <p class="max-w-[190px] truncate font-medium text-gray-800 dark:text-gray-100" :title="inviterName(inviter)">{{ inviterName(inviter) }}</p>
                      <p class="max-w-[190px] truncate text-[10px] text-gray-400" :title="inviter.email">{{ inviter.email || `#${inviter.inviter_id}` }}</p>
                    </div>
                  </div>
                </td>
                <td class="px-3 py-3 font-mono text-xs text-gray-500">{{ inviter.aff_code || '—' }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(inviter.total_invited) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(inviter.active_users) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(inviter.requests) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatTokens(inviter.total_tokens) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatMoney(inviter.total_cost) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs font-semibold text-primary-600 dark:text-primary-400">{{ formatMoney(inviter.actual_cost) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs text-gray-500">{{ formatMoney(inviter.account_cost) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs text-blue-600 dark:text-blue-400">{{ formatMoney(inviter.period_recharge) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs font-semibold text-emerald-600 dark:text-emerald-400">{{ formatMoney(inviter.period_rebate) }}</td>
                <td class="px-3 py-3 whitespace-nowrap text-xs text-gray-500">{{ formatDateTime(inviter.last_active_at) }}</td>
                <td class="px-4 py-3 text-right">
                  <button type="button" class="text-xs font-semibold text-primary-600 hover:text-primary-700 dark:text-primary-400" @click="openCustomers(inviter)">
                    {{ t('admin.affiliateStats.viewCustomers') }}
                  </button>
                </td>
              </tr>
              <tr v-if="!loading && !inviters.length">
                <td colspan="13" class="px-4 py-14 text-center text-sm text-gray-400">{{ t('admin.affiliateStats.noData') }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="inviters.length" class="flex items-center justify-between border-t border-gray-100 px-4 py-3 text-xs text-gray-500 dark:border-dark-700">
          <span>{{ t('admin.referralStats.pageInfo', { page: page, pages: pages }) }}</span>
          <div class="flex gap-2">
            <button type="button" class="btn btn-secondary px-3 py-1.5" :disabled="page <= 1" @click="page--">{{ t('admin.referralStats.previous') }}</button>
            <button type="button" class="btn btn-secondary px-3 py-1.5" :disabled="page >= pages" @click="page++">{{ t('admin.referralStats.next') }}</button>
          </div>
        </div>
      </section>

      <p class="px-1 text-[11px] leading-5 text-gray-400">{{ t('admin.affiliateStats.footnote') }}</p>
    </div>

    <Teleport to="body">
      <div v-if="selectedInviter" class="fixed inset-0 z-[80] flex items-center justify-center bg-black/40 p-4" @click.self="closeCustomers">
        <section class="flex max-h-[88vh] w-full max-w-6xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl dark:bg-dark-800" role="dialog" aria-modal="true" :aria-label="t('admin.affiliateStats.modalTitle')">
          <header class="flex items-start justify-between border-b border-gray-100 px-5 py-4 dark:border-dark-700">
            <div>
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.affiliateStats.modalTitle') }} · {{ inviterName(selectedInviter) }}</h2>
              <p class="mt-1 text-xs text-gray-400">{{ t('admin.affiliateStats.modalSubtitle') }}</p>
            </div>
            <button type="button" class="rounded-lg p-2 text-gray-400 hover:bg-gray-100 dark:hover:bg-dark-700" :aria-label="t('admin.affiliateStats.close')" @click="closeCustomers">
              <Icon name="x" size="sm" />
            </button>
          </header>
          <div class="overflow-auto">
            <table class="w-full min-w-[1050px] text-sm">
              <thead class="sticky top-0 bg-gray-50 text-left text-[11px] text-gray-500 dark:bg-dark-700">
                <tr>
                  <th class="px-5 py-3 font-medium">{{ t('admin.affiliateStats.username') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('admin.affiliateStats.email') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('admin.affiliateStats.invitedAt') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.requestsColumn') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.tokensColumn') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.standardCostColumn') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.actualCostColumn') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.rechargeColumn') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.affiliateStats.rebateColumn') }}</th>
                  <th class="px-5 py-3 text-right font-medium">{{ t('admin.affiliateStats.lastActive') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="user in users" :key="user.invitee_id" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="px-5 py-3 font-medium text-gray-800 dark:text-gray-100">{{ user.username || `#${user.invitee_id}` }}</td>
                  <td class="max-w-[240px] truncate px-3 py-3 text-xs text-gray-500" :title="user.email">{{ user.email || '—' }}</td>
                  <td class="px-3 py-3 whitespace-nowrap text-xs text-gray-500">{{ formatDateTime(user.invited_at) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(user.requests) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs">{{ formatTokens(user.total_tokens) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs">{{ formatMoney(user.total_cost) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs font-semibold text-primary-600 dark:text-primary-400">{{ formatMoney(user.actual_cost) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs text-blue-600 dark:text-blue-400">{{ formatMoney(user.period_recharge) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs font-semibold text-emerald-600 dark:text-emerald-400">{{ formatMoney(user.period_rebate) }}</td>
                  <td class="px-5 py-3 text-right text-xs text-gray-500">{{ formatDateTime(user.last_active_at) }}</td>
                </tr>
              </tbody>
            </table>
            <p v-if="userLoading" class="py-16 text-center text-sm text-gray-400">{{ t('admin.affiliateStats.loading') }}</p>
            <p v-else-if="!users.length" class="py-16 text-center text-sm text-gray-400">{{ t('admin.affiliateStats.noUsers') }}</p>
          </div>
        </section>
      </div>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import * as XLSX from 'xlsx'

import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  getAffiliateInvitees,
  getAffiliateStats,
  type AffiliateInviterStat,
  type AffiliateInviteeStat,
  type AffiliateStatsResponse,
} from '@/api/admin/affiliates'
import { useAppStore } from '@/stores/app'
import {
  getReferralDateRange,
  formatReferralMoney,
  formatReferralTokens,
  type ReferralPeriod,
} from '@/utils/referralStats'

const { t } = useI18n()
const appStore = useAppStore()
const initialRange = getReferralDateRange('month')
const period = ref<ReferralPeriod>('month')
const startDate = ref(initialRange.startDate)
const endDate = ref(initialRange.endDate)
const keyword = ref('')
const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Shanghai'
const loading = ref(false)
const exporting = ref(false)
const stats = ref<AffiliateStatsResponse | null>(null)
const page = ref(1)
const pageSize = 10
const trendMetric = ref<'usage' | 'rebate'>('usage')
const rankMetric = ref<'actual' | 'recharge' | 'rebate'>('actual')
let loadSequence = 0

const selectedInviter = ref<AffiliateInviterStat | null>(null)
const users = ref<AffiliateInviteeStat[]>([])
const userLoading = ref(false)
let userSequence = 0

const emptyTotals = {
  inviter_count: 0, invited_users: 0, active_users: 0, requests: 0,
  input_tokens: 0, output_tokens: 0, cache_tokens: 0, total_tokens: 0,
  total_cost: 0, actual_cost: 0, account_cost: 0, period_recharge: 0, period_rebate: 0,
}
const totals = computed(() => stats.value?.totals ?? emptyTotals)
const inviters = computed(() => stats.value?.inviters ?? [])
const trend = computed(() => stats.value?.trend ?? [])
const pages = computed(() => Math.max(1, Math.ceil(inviters.value.length / pageSize)))
const pagedInviters = computed(() => inviters.value.slice((page.value - 1) * pageSize, page.value * pageSize))
const ranking = computed(() => [...(stats.value?.ranking ?? [])].sort((a, b) => rankValue(b) - rankValue(a)).slice(0, 5))

function rankValue(inviter: AffiliateInviterStat): number {
  if (rankMetric.value === 'recharge') return inviter.period_recharge
  if (rankMetric.value === 'rebate') return inviter.period_rebate
  return inviter.actual_cost
}

const chart = computed(() => {
  const left = 42
  const right = 704
  const top = 20
  const bottom = 180
  const data = trend.value
  const primaryKey = trendMetric.value === 'usage' ? 'actual_cost' : 'rebate'
  const maxValue = Math.max(1, ...data.flatMap(item => trendMetric.value === 'usage'
    ? [item.actual_cost, item.total_cost]
    : [item.rebate]))
  const x = (index: number) => left + (data.length <= 1 ? 0 : index * (right - left) / (data.length - 1))
  const y = (value: number) => bottom - value / maxValue * (bottom - top)
  const path = (key: 'actual_cost' | 'total_cost' | 'rebate') => data
    .map((item, index) => `${index === 0 ? 'M' : 'L'}${x(index).toFixed(1)} ${y(item[key]).toFixed(1)}`)
    .join(' ')
  const primaryPath = path(primaryKey)
  const secondaryPath = path('total_cost')
  const areaPath = data.length ? `${primaryPath} L${x(data.length - 1)} ${bottom} L${x(0)} ${bottom} Z` : ''
  const ticks = [0, 0.5, 1].map(ratio => ({ y: bottom - ratio * (bottom - top), label: `$${formatAxis(maxValue * ratio)}` }))
  const points = data.map((item, index) => ({ x: x(index), y: y(item[primaryKey]), date: item.date, value: item[primaryKey] }))
  return { primaryPath, secondaryPath, areaPath, ticks, points }
})

function formatAxis(value: number): string {
  if (value >= 1000) return `${(value / 1000).toFixed(value >= 10_000 ? 0 : 1)}k`
  return value.toFixed(value < 1 ? 2 : 0)
}
function formatNumber(value: number): string { return Number(value ?? 0).toLocaleString('en-US') }
function formatTokens(value: number): string { return formatReferralTokens(value) }
function formatMoney(value: number): string { return formatReferralMoney(value) }
function inviterName(inviter: AffiliateInviterStat): string { return inviter.username || inviter.email || `#${inviter.inviter_id}` }
function inviterInitial(inviter: AffiliateInviterStat): string { return Array.from(inviterName(inviter))[0]?.toUpperCase() || '?' }
function formatDateTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }).format(date)
}
function baseParams() {
  return { start_date: startDate.value, end_date: endDate.value, keyword: keyword.value.trim() || undefined, timezone }
}
async function loadStats() {
  if (!startDate.value || !endDate.value) return
  const sequence = ++loadSequence
  loading.value = true
  page.value = 1
  try {
    const result = await getAffiliateStats(baseParams())
    if (sequence === loadSequence) stats.value = result
  } catch (error) {
    if (sequence === loadSequence) appStore.showError(error instanceof Error ? error.message : t('admin.affiliateStats.loadFailed'))
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}
function applyFilters() { void loadStats() }
function markCustom() { period.value = 'custom' }
function onPeriodChange() {
  if (period.value === 'custom') return
  const range = getReferralDateRange(period.value)
  startDate.value = range.startDate
  endDate.value = range.endDate
  void loadStats()
}
function resetFilters() {
  const range = getReferralDateRange('month')
  period.value = 'month'
  startDate.value = range.startDate
  endDate.value = range.endDate
  keyword.value = ''
  void loadStats()
}
async function openCustomers(inviter: AffiliateInviterStat) {
  selectedInviter.value = inviter
  users.value = []
  const sequence = ++userSequence
  userLoading.value = true
  try {
    const result = await getAffiliateInvitees({ ...baseParams(), inviter_id: inviter.inviter_id })
    if (sequence === userSequence) users.value = result
  } catch (error) {
    if (sequence === userSequence) appStore.showError(error instanceof Error ? error.message : t('admin.affiliateStats.loadFailed'))
  } finally {
    if (sequence === userSequence) userLoading.value = false
  }
}
function closeCustomers() { selectedInviter.value = null; userSequence++ }

async function exportReport() {
  exporting.value = true
  try {
    const details = await getAffiliateInvitees(baseParams())
    const summaryRows = inviters.value.map(item => ({
      [t('admin.affiliateStats.inviter')]: inviterName(item),
      [t('admin.affiliateStats.email')]: item.email,
      [t('admin.affiliateStats.affCode')]: item.aff_code,
      [t('admin.affiliateStats.totalInvited')]: item.total_invited,
      [t('admin.affiliateStats.activeCustomers')]: item.active_users,
      [t('admin.affiliateStats.requests')]: item.requests,
      [t('admin.affiliateStats.tokens')]: item.total_tokens,
      [t('admin.affiliateStats.standardCostColumn')]: item.total_cost,
      [t('admin.affiliateStats.actualCostColumn')]: item.actual_cost,
      [t('admin.affiliateStats.accountCost')]: item.account_cost,
      [t('admin.affiliateStats.rechargeColumn')]: item.period_recharge,
      [t('admin.affiliateStats.rebateColumn')]: item.period_rebate,
      [t('admin.affiliateStats.lastActive')]: item.last_active_at || '',
    }))
    const detailRows = details.map(item => ({
      [t('admin.affiliateStats.username')]: item.username,
      [t('admin.affiliateStats.email')]: item.email,
      [t('admin.affiliateStats.invitedAt')]: item.invited_at || '',
      [t('admin.affiliateStats.requestsColumn')]: item.requests,
      [t('admin.affiliateStats.tokensColumn')]: item.total_tokens,
      [t('admin.affiliateStats.standardCostColumn')]: item.total_cost,
      [t('admin.affiliateStats.actualCostColumn')]: item.actual_cost,
      [t('admin.affiliateStats.rebateColumn')]: item.period_rebate,
      [t('admin.affiliateStats.lastActive')]: item.last_active_at || '',
    }))
    const workbook = XLSX.utils.book_new()
    XLSX.utils.book_append_sheet(workbook, XLSX.utils.json_to_sheet(summaryRows), t('admin.affiliateStats.tableTitle').slice(0, 31))
    XLSX.utils.book_append_sheet(workbook, XLSX.utils.json_to_sheet(detailRows), t('admin.affiliateStats.modalTitle').slice(0, 31))
    XLSX.writeFile(workbook, `affiliate-stats-${startDate.value}-${endDate.value}.xlsx`)
    appStore.showSuccess(t('admin.affiliateStats.exportSuccess'))
  } catch (error) {
    appStore.showError(error instanceof Error ? error.message : t('admin.affiliateStats.exportFailed'))
  } finally {
    exporting.value = false
  }
}

onMounted(() => { void loadStats() })
</script>
