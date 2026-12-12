<template>
  <AppLayout>
    <div class="mx-auto max-w-[1500px] space-y-4 px-4 py-5 sm:px-6 lg:px-7">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-2xl font-bold tracking-tight text-gray-900 dark:text-white">
            {{ t('admin.referralStats.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">
            {{ t('admin.referralStats.description') }}
          </p>
        </div>
        <button type="button" class="btn btn-secondary" :disabled="exporting || loading" @click="exportReport">
          <Icon name="download" size="sm" />
          {{ t('admin.referralStats.export') }}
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
          <label class="grid min-w-[240px] flex-1 gap-1.5 text-xs text-gray-500 dark:text-dark-400 sm:max-w-sm">
            {{ t('common.search') }}
            <input
              v-model="keyword"
              type="search"
              class="input"
              :placeholder="t('admin.referralStats.searchPlaceholder')"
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

      <section class="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-5">
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.referralStats.channels') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ totals.channel_count }}</p>
          <p class="mt-1 text-[11px] text-gray-400">{{ t('admin.referralStats.tableHint') }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.referralStats.activeUsers') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatNumber(totals.active_users) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">{{ t('admin.referralStats.requests') }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.referralStats.requests') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatNumber(totals.requests) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">COUNT(*)</p>
        </div>
        <div class="card p-4">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.referralStats.tokens') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-gray-900 dark:text-white">{{ formatTokens(totals.total_tokens) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">{{ formatTokens(totals.input_tokens) }} / {{ formatTokens(totals.output_tokens) }}</p>
        </div>
        <div class="card p-4 max-xl:col-span-2 xl:col-span-1">
          <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('admin.referralStats.actualCost') }}</p>
          <p class="mt-2 text-2xl font-bold tracking-tight text-primary-600 dark:text-primary-400">{{ formatMoney(totals.actual_cost) }}</p>
          <p class="mt-1 text-[11px] text-gray-400">
            {{ t('admin.referralStats.standardCost') }} {{ formatMoney(totals.total_cost) }}
          </p>
        </div>
      </section>

      <section class="grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1.65fr)_minmax(280px,.85fr)]">
        <div class="card overflow-hidden">
          <div class="flex items-center justify-between px-5 pb-1 pt-4">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.referralStats.trendTitle') }}</h2>
            <div class="flex items-center gap-3 text-[11px] text-gray-500">
              <span><i class="mr-1 inline-block h-2 w-2 rounded-full bg-primary-500"></i>{{ t('admin.referralStats.trendActual') }}</span>
              <span><i class="mr-1 inline-block h-2 w-2 rounded-full bg-teal-500"></i>{{ t('admin.referralStats.trendStandard') }}</span>
            </div>
          </div>
          <div v-if="trend.length" class="px-3 pb-3">
            <svg viewBox="0 0 720 220" class="h-[210px] w-full" role="img" :aria-label="t('admin.referralStats.trendTitle')">
              <g stroke="currentColor" class="text-gray-100 dark:text-dark-700">
                <path v-for="tick in chart.ticks" :key="tick.y" :d="`M42 ${tick.y}H704`" />
              </g>
              <g class="fill-gray-400 text-[10px]">
                <text v-for="tick in chart.ticks" :key="`label-${tick.y}`" x="34" :y="tick.y + 3" text-anchor="end">{{ tick.label }}</text>
              </g>
              <path :d="chart.areaPath" fill="rgba(139,92,246,.10)" />
              <path :d="chart.standardPath" fill="none" stroke="#14b8a6" stroke-width="2" stroke-dasharray="5 5" />
              <path :d="chart.actualPath" fill="none" stroke="#8b5cf6" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" />
              <circle
                v-for="(point, index) in chart.points"
                :key="`point-${index}`"
                :cx="point.x"
                :cy="point.y"
                r="3.2"
                fill="#fff"
                stroke="#8b5cf6"
                stroke-width="2"
              >
                <title>{{ point.date }} · {{ formatMoney(point.actual) }}</title>
              </circle>
              <text x="42" y="211" class="fill-gray-400 text-[10px]">{{ trend[0]?.date }}</text>
              <text x="704" y="211" text-anchor="end" class="fill-gray-400 text-[10px]">{{ trend[trend.length - 1]?.date }}</text>
            </svg>
          </div>
          <div v-else class="grid h-[210px] place-items-center text-sm text-gray-400">
            {{ t('admin.referralStats.chartEmpty') }}
          </div>
        </div>

        <div class="card p-4">
          <div class="mb-2 flex items-center justify-between">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.referralStats.rankingTitle') }}</h2>
            <span class="text-[10px] text-gray-400">{{ t('admin.referralStats.rankingSub') }}</span>
          </div>
          <div v-if="ranking.length">
            <div v-for="(channel, index) in ranking" :key="channel.note || '__unassigned__'" class="flex items-center gap-3 border-b border-gray-100 py-2.5 last:border-0 dark:border-dark-700">
              <span class="grid h-6 w-6 shrink-0 place-items-center rounded-md bg-primary-50 text-[10px] font-bold text-primary-600 dark:bg-primary-900/30 dark:text-primary-300">{{ index + 1 }}</span>
              <div class="min-w-0 flex-1">
                <p class="truncate text-xs font-semibold text-gray-800 dark:text-gray-100">{{ noteLabel(channel) }}</p>
                <p class="text-[10px] text-gray-400">{{ t('admin.referralStats.customerCount', { count: channel.user_count }) }}</p>
              </div>
              <strong class="font-mono text-xs font-semibold text-gray-800 dark:text-gray-100">{{ formatMoney(channel.actual_cost) }}</strong>
            </div>
          </div>
          <p v-else class="py-12 text-center text-sm text-gray-400">{{ t('admin.referralStats.noData') }}</p>
        </div>
      </section>

      <section class="card overflow-hidden">
        <div class="flex flex-wrap items-center justify-between gap-2 px-5 py-4">
          <div>
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.referralStats.tableTitle') }}</h2>
            <p class="mt-0.5 text-[11px] text-gray-400">{{ t('admin.referralStats.tableHint') }}</p>
          </div>
          <span class="text-xs text-gray-400">{{ channels.length }}</span>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[980px] border-collapse text-sm">
            <thead>
              <tr class="bg-gray-50 text-left text-[11px] text-gray-500 dark:bg-dark-700/50 dark:text-dark-300">
                <th class="px-4 py-3 font-medium">{{ t('admin.referralStats.channel') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.customers') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.requests') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.totalTokens') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.standardCostColumn') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.actualCostColumn') }}</th>
                <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.accountCost') }}</th>
                <th class="px-3 py-3 font-medium">{{ t('admin.referralStats.lastActive') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('admin.referralStats.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="channel in pagedChannels" :key="channel.note || '__unassigned__'" class="border-t border-gray-100 dark:border-dark-700">
                <td class="px-4 py-3">
                  <div class="flex items-center gap-2.5 font-medium text-gray-800 dark:text-gray-100">
                    <span class="grid h-8 w-8 place-items-center rounded-lg bg-primary-50 text-xs font-bold text-primary-600 dark:bg-primary-900/30 dark:text-primary-300">{{ channelInitial(channel) }}</span>
                    <span class="max-w-[240px] truncate" :title="noteLabel(channel)">{{ noteLabel(channel) }}</span>
                  </div>
                </td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(channel.user_count) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(channel.requests) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatTokens(channel.total_tokens) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs">{{ formatMoney(channel.total_cost) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs font-semibold text-primary-600 dark:text-primary-400">{{ formatMoney(channel.actual_cost) }}</td>
                <td class="px-3 py-3 text-right font-mono text-xs text-gray-500">{{ formatMoney(channel.account_cost) }}</td>
                <td class="px-3 py-3 whitespace-nowrap text-xs text-gray-500">{{ formatDateTime(channel.last_active_at) }}</td>
                <td class="px-4 py-3 text-right">
                  <button type="button" class="text-xs font-semibold text-primary-600 hover:text-primary-700 dark:text-primary-400" @click="openCustomers(channel)">
                    {{ t('admin.referralStats.viewCustomers') }}
                  </button>
                </td>
              </tr>
              <tr v-if="!loading && !channels.length">
                <td colspan="9" class="px-4 py-14 text-center text-sm text-gray-400">{{ t('admin.referralStats.noData') }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="channels.length" class="flex items-center justify-between border-t border-gray-100 px-4 py-3 text-xs text-gray-500 dark:border-dark-700">
          <span>{{ t('admin.referralStats.pageInfo', { page: channelPage, pages: channelPages }) }}</span>
          <div class="flex gap-2">
            <button type="button" class="btn btn-secondary px-3 py-1.5" :disabled="channelPage <= 1" @click="channelPage--">{{ t('admin.referralStats.previous') }}</button>
            <button type="button" class="btn btn-secondary px-3 py-1.5" :disabled="channelPage >= channelPages" @click="channelPage++">{{ t('admin.referralStats.next') }}</button>
          </div>
        </div>
      </section>

      <p class="px-1 text-[11px] leading-5 text-gray-400">{{ t('admin.referralStats.footnote') }}</p>
    </div>

    <Teleport to="body">
      <div v-if="selectedChannel" class="fixed inset-0 z-[80] flex items-center justify-center bg-black/40 p-4" @click.self="closeCustomers">
        <section class="flex max-h-[88vh] w-full max-w-6xl flex-col overflow-hidden rounded-2xl bg-white shadow-2xl dark:bg-dark-800" role="dialog" aria-modal="true" :aria-label="t('admin.referralStats.modalTitle')">
          <header class="flex items-start justify-between border-b border-gray-100 px-5 py-4 dark:border-dark-700">
            <div>
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
                {{ t('admin.referralStats.modalTitle') }} · {{ noteLabel(selectedChannel) }}
              </h2>
              <p class="mt-1 text-xs text-gray-400">{{ t('admin.referralStats.modalSubtitle') }}</p>
            </div>
            <button type="button" class="rounded-lg p-2 text-gray-400 hover:bg-gray-100 dark:hover:bg-dark-700" :aria-label="t('admin.referralStats.close')" @click="closeCustomers">
              <Icon name="x" size="sm" />
            </button>
          </header>
          <div class="overflow-auto">
            <table class="w-full min-w-[850px] text-sm">
              <thead class="sticky top-0 bg-gray-50 text-left text-[11px] text-gray-500 dark:bg-dark-700">
                <tr>
                  <th class="px-5 py-3 font-medium">{{ t('admin.referralStats.username') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('admin.referralStats.email') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.requests') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.totalTokens') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.standardCostColumn') }}</th>
                  <th class="px-3 py-3 text-right font-medium">{{ t('admin.referralStats.actualCostColumn') }}</th>
                  <th class="px-5 py-3 text-right font-medium">{{ t('admin.referralStats.lastActiveColumn') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="user in users" :key="user.user_id" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="px-5 py-3 font-medium text-gray-800 dark:text-gray-100">{{ user.username || `#${user.user_id}` }}</td>
                  <td class="max-w-[280px] truncate px-3 py-3 text-xs text-gray-500" :title="user.email">{{ user.email || '—' }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs">{{ formatNumber(user.requests) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs">{{ formatTokens(user.total_tokens) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs">{{ formatMoney(user.total_cost) }}</td>
                  <td class="px-3 py-3 text-right font-mono text-xs font-semibold text-primary-600 dark:text-primary-400">{{ formatMoney(user.actual_cost) }}</td>
                  <td class="px-5 py-3 text-right text-xs text-gray-500">{{ formatDateTime(user.last_active_at) }}</td>
                </tr>
              </tbody>
            </table>
            <p v-if="userLoading" class="py-16 text-center text-sm text-gray-400">{{ t('admin.referralStats.loading') }}</p>
            <p v-else-if="!users.length" class="py-16 text-center text-sm text-gray-400">{{ t('admin.referralStats.noUsers') }}</p>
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
  getReferralStats,
  getReferralUsers,
  type ReferralChannelStat,
  type ReferralStatsResponse,
  type ReferralUserStat,
} from '@/api/admin/usage'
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
const stats = ref<ReferralStatsResponse | null>(null)
const channelPage = ref(1)
const pageSize = 10
let loadSequence = 0

const selectedChannel = ref<ReferralChannelStat | null>(null)
const users = ref<ReferralUserStat[]>([])
const userLoading = ref(false)
let userLoadSequence = 0

const totals = computed(() => stats.value?.totals ?? {
  channel_count: 0,
  active_users: 0,
  requests: 0,
  input_tokens: 0,
  output_tokens: 0,
  cache_tokens: 0,
  total_tokens: 0,
  total_cost: 0,
  actual_cost: 0,
  account_cost: 0,
})
const channels = computed(() => stats.value?.channels ?? [])
const ranking = computed(() => stats.value?.ranking ?? [])
const trend = computed(() => stats.value?.trend ?? [])
const channelPages = computed(() => Math.max(1, Math.ceil(channels.value.length / pageSize)))
const pagedChannels = computed(() => {
  const start = (channelPage.value - 1) * pageSize
  return channels.value.slice(start, start + pageSize)
})

const chart = computed(() => {
  const left = 42
  const right = 704
  const top = 20
  const bottom = 180
  const data = trend.value
  const maxValue = Math.max(1, ...data.flatMap(item => [item.actual_cost, item.total_cost]))
  const x = (index: number) => left + (data.length <= 1 ? 0 : index * (right - left) / (data.length - 1))
  const y = (value: number) => bottom - value / maxValue * (bottom - top)
  const line = (key: 'actual_cost' | 'total_cost') => data
    .map((item, index) => `${index === 0 ? 'M' : 'L'}${x(index).toFixed(1)} ${y(item[key]).toFixed(1)}`)
    .join(' ')
  const actualPath = line('actual_cost')
  const standardPath = line('total_cost')
  const areaPath = data.length
    ? `${actualPath} L${x(data.length - 1)} ${bottom} L${x(0)} ${bottom} Z`
    : ''
  const ticks = [0, 0.5, 1].map(ratio => ({
    y: bottom - ratio * (bottom - top),
    label: `$${formatAxisNumber(maxValue * ratio)}`,
  }))
  const points = data.map((item, index) => ({
    x: x(index),
    y: y(item.actual_cost),
    date: item.date,
    actual: item.actual_cost,
  }))
  return { actualPath, standardPath, areaPath, ticks, points }
})

function formatAxisNumber(value: number): string {
  if (value >= 1000) return `${(value / 1000).toFixed(value >= 10_000 ? 0 : 1)}k`
  return value.toFixed(value < 1 ? 2 : 0)
}

function formatNumber(value: number): string {
  return Number(value ?? 0).toLocaleString('en-US')
}

function formatTokens(value: number): string {
  return formatReferralTokens(value)
}

function formatMoney(value: number): string {
  return formatReferralMoney(value)
}

function noteLabel(channel: ReferralChannelStat): string {
  return channel.unassigned ? t('admin.referralStats.unassigned') : channel.note
}

function channelInitial(channel: ReferralChannelStat): string {
  return channel.unassigned ? '—' : Array.from(channel.note)[0]?.toUpperCase() || '?'
}

function formatDateTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('zh-CN', {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  }).format(date)
}

function baseParams() {
  return {
    start_date: startDate.value,
    end_date: endDate.value,
    keyword: keyword.value.trim() || undefined,
    timezone,
  }
}

async function loadStats() {
  if (!startDate.value || !endDate.value) return
  const sequence = ++loadSequence
  loading.value = true
  channelPage.value = 1
  try {
    const result = await getReferralStats(baseParams())
    if (sequence === loadSequence) stats.value = result
  } catch (error) {
    if (sequence === loadSequence) {
      appStore.showError(error instanceof Error ? error.message : t('admin.referralStats.loadFailed'))
    }
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

function applyFilters() {
  void loadStats()
}

function markCustom() {
  period.value = 'custom'
}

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

async function openCustomers(channel: ReferralChannelStat) {
  selectedChannel.value = channel
  users.value = []
  const sequence = ++userLoadSequence
  userLoading.value = true
  try {
    const result = await getReferralUsers({
      ...baseParams(),
      note: channel.unassigned ? undefined : channel.note,
      unassigned: channel.unassigned || undefined,
    })
    if (sequence === userLoadSequence) users.value = result
  } catch (error) {
    if (sequence === userLoadSequence) {
      appStore.showError(error instanceof Error ? error.message : t('admin.referralStats.loadFailed'))
    }
  } finally {
    if (sequence === userLoadSequence) userLoading.value = false
  }
}

function closeCustomers() {
  selectedChannel.value = null
  userLoadSequence++
}

function exportReport() {
  exporting.value = true
  try {
    const rows = channels.value.map(channel => ({
      [t('admin.referralStats.channel')]: noteLabel(channel),
      [t('admin.referralStats.customers')]: channel.user_count,
      [t('admin.referralStats.requests')]: channel.requests,
      [t('admin.referralStats.totalTokens')]: channel.total_tokens,
      [t('admin.referralStats.standardCostColumn')]: channel.total_cost,
      [t('admin.referralStats.actualCostColumn')]: channel.actual_cost,
      [t('admin.referralStats.accountCost')]: channel.account_cost,
      [t('admin.referralStats.lastActive')]: channel.last_active_at || '',
    }))
    const totalRow = {
      [t('admin.referralStats.channel')]: t('admin.referralStats.total'),
      [t('admin.referralStats.customers')]: totals.value.active_users,
      [t('admin.referralStats.requests')]: totals.value.requests,
      [t('admin.referralStats.totalTokens')]: totals.value.total_tokens,
      [t('admin.referralStats.standardCostColumn')]: totals.value.total_cost,
      [t('admin.referralStats.actualCostColumn')]: totals.value.actual_cost,
      [t('admin.referralStats.accountCost')]: totals.value.account_cost,
      [t('admin.referralStats.lastActive')]: '',
    }
    const worksheet = XLSX.utils.json_to_sheet([...rows, totalRow])
    worksheet['!cols'] = [
      { wch: 24 }, { wch: 10 }, { wch: 14 }, { wch: 16 },
      { wch: 15 }, { wch: 15 }, { wch: 15 }, { wch: 22 },
    ]
    const workbook = XLSX.utils.book_new()
    XLSX.utils.book_append_sheet(workbook, worksheet, t('admin.referralStats.tableTitle').slice(0, 31))
    XLSX.writeFile(workbook, `channel-customer-stats-${startDate.value}-${endDate.value}.xlsx`)
    appStore.showSuccess(t('admin.referralStats.exportSuccess'))
  } finally {
    exporting.value = false
  }
}

onMounted(() => {
  void loadStats()
})
</script>
