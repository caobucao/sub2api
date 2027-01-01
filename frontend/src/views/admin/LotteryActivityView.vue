<template>
  <AppLayout>
    <div class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <RouterLink :to="{ name: 'AdminLotteries' }" class="btn btn-secondary">
          <Icon name="arrowLeft" size="sm" class="mr-1.5" />
          {{ t('admin.lottery.backToList') }}
        </RouterLink>
        <button
          type="button"
          class="btn btn-secondary"
          :aria-label="t('common.refresh')"
          :title="t('common.refresh')"
          :disabled="controlsBusy"
          @click="refreshActivity()"
        >
          <Icon name="refresh" size="md" :class="{ 'animate-spin': activityLoading }" />
        </button>
      </div>

      <p v-if="activityError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ activityError }}</p>
      <div v-if="!activity && activityLoading" class="card p-5 text-sm text-gray-500" role="status">
        {{ t('common.loading') }}
      </div>

      <template v-if="activity && activityState">
        <section class="card p-5 sm:p-6" aria-labelledby="lottery-activity-name">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2">
                <h2 id="lottery-activity-name" class="break-words text-xl font-semibold text-gray-900 dark:text-white">
                  {{ activity.name }}
                </h2>
                <span :class="['badge', lotteryStatusBadge[activityState]]">
                  {{ t('admin.lottery.status.' + activityState) }}
                </span>
              </div>
              <p class="mt-1 break-all font-mono text-sm text-gray-500 dark:text-gray-400">{{ activity.slug }}</p>
            </div>

            <div class="flex flex-wrap gap-2">
              <button type="button" class="btn btn-secondary" :disabled="controlsBusy" @click="showEditor = true">
                {{ t('admin.lottery.editActivity') }}
              </button>
              <button
                v-if="activationLabel"
                type="button"
                class="btn btn-primary"
                :disabled="controlsBusy"
                @click="changeStatus('active')"
              >
                {{ t(activationLabel) }}
              </button>
              <button
                v-if="activityState === 'active' || activityState === 'upcoming'"
                type="button"
                class="btn btn-secondary"
                :disabled="controlsBusy"
                @click="changeStatus('paused')"
              >
                {{ t('admin.lottery.pause') }}
              </button>
              <button
                v-if="activity.status !== 'closed'"
                type="button"
                class="btn btn-secondary"
                :disabled="controlsBusy"
                @click="showCloseConfirmation = true"
              >
                {{ t('admin.lottery.close') }}
              </button>
            </div>
          </div>

          <dl class="mt-5 grid grid-cols-1 gap-4 border-t border-gray-100 pt-5 sm:grid-cols-2 xl:grid-cols-4 dark:border-dark-700">
            <div>
              <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.lottery.form.startsAt') }}</dt>
              <dd class="mt-1 text-sm font-medium">
                <time :datetime="activity.starts_at">{{ formatDateTimeToMinute(activity.starts_at) }}</time>
              </dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.lottery.form.endsAt') }}</dt>
              <dd class="mt-1 text-sm font-medium">
                <time :datetime="activity.ends_at">{{ formatDateTimeToMinute(activity.ends_at) }}</time>
              </dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.lottery.form.minRedeemValue') }}</dt>
              <dd class="mt-1 text-sm font-medium tabular-nums">{{ formatLotteryAmount(activity.min_redeem_value) }}</dd>
            </div>
            <div>
              <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.lottery.form.freePrizeMaxValue') }}</dt>
              <dd class="mt-1 text-sm font-medium tabular-nums">{{ formatLotteryAmount(activity.free_prize_max_value) }}</dd>
            </div>
            <div v-if="activity.activity_url" class="sm:col-span-2 xl:col-span-4">
              <dt class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.lottery.form.activityUrl') }}</dt>
              <dd class="mt-1 break-all text-sm font-medium">{{ activity.activity_url }}</dd>
            </div>
          </dl>

          <p v-if="activity.description" class="mt-4 whitespace-pre-wrap break-words text-sm text-gray-600 dark:text-gray-300">
            {{ activity.description }}
          </p>
        </section>

        <section class="card overflow-hidden" aria-labelledby="lottery-prize-management">
          <div class="flex flex-wrap items-center justify-between gap-3 p-5">
            <h2 id="lottery-prize-management" class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('admin.lottery.prizeManagement') }}
            </h2>
            <button
              v-if="canEditPrizes"
              type="button"
              class="btn btn-primary"
              :disabled="controlsBusy"
              @click="openPrizeEditor()"
            >
              <Icon name="plus" size="md" class="mr-1" />
              {{ t('admin.lottery.prize.add') }}
            </button>
          </div>
          <p
            v-if="prizes.length && activityState !== 'closed' && activityState !== 'ended' && !hasAvailableFreePrize"
            class="mx-5 mb-4 rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-300"
          >
            {{ t('admin.lottery.prize.noFreePrizeAvailable') }}
          </p>

          <DataTable :columns="prizeColumns" :data="prizes" :virtualize-threshold="Number.POSITIVE_INFINITY">
            <template #cell-name="{ row }">
              <span class="block max-w-72 whitespace-normal break-words font-medium text-gray-900 dark:text-white">{{ row.name }}</span>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t(row.kind === 'balance' ? 'admin.lottery.prize.balance' : 'admin.lottery.prize.noPrize') }}
              </p>
            </template>
            <template #cell-value="{ row }">
              <span class="tabular-nums">{{ row.kind === 'balance' ? formatLotteryAmount(row.value) : '—' }}</span>
            </template>
            <template #cell-pool="{ row }">
              {{ t(isFreePrize(row) ? 'admin.lottery.prize.freeAndRedeem' : 'admin.lottery.prize.redeemOnly') }}
            </template>
            <template #cell-stock="{ row }">
              <span class="whitespace-nowrap tabular-nums">
                {{ row.kind === 'balance' ? row.available + ' / ' + row.stock_total : t('admin.lottery.prize.unlimited') }}
              </span>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.lottery.prize.awardedCount', { count: row.awarded }) }}
              </p>
            </template>
            <template #cell-enabled="{ row }">
              <span :class="['badge', row.enabled ? 'badge-success' : 'badge-gray']">
                {{ t(row.enabled ? 'common.enabled' : 'common.disabled') }}
              </span>
            </template>
            <template #cell-actions="{ row }">
              <button
                type="button"
                class="rounded-lg p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-600 dark:hover:text-gray-300"
                :aria-label="t('admin.lottery.prize.edit')"
                :title="t('admin.lottery.prize.edit')"
                :disabled="controlsBusy"
                @click="openPrizeEditor(row)"
              >
                <Icon name="edit" size="sm" />
              </button>
            </template>
            <template #empty>
              <EmptyState :title="t('admin.lottery.noPrizes')" />
            </template>
          </DataTable>
        </section>

        <section class="card overflow-hidden" aria-labelledby="lottery-draw-history">
          <div class="space-y-3 p-5">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <h2 id="lottery-draw-history" class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('admin.lottery.drawHistory') }}
              </h2>
              <form class="flex flex-wrap items-center gap-2" @submit.prevent="applyUserFilter()">
                <input
                  v-model.trim="userFilterInput"
                  type="search"
                  class="input w-full sm:w-40"
                  inputmode="numeric"
                  maxlength="19"
                  :aria-label="t('admin.lottery.columns.user')"
                  :placeholder="t('admin.lottery.columns.user')"
                />
                <button type="submit" class="btn btn-secondary">{{ t('common.filter') }}</button>
                <button
                  v-if="userFilterInput || appliedUserId"
                  type="button"
                  class="btn btn-secondary"
                  @click="clearUserFilter"
                >
                  {{ t('common.clear') }}
                </button>
                <button
                  type="button"
                  class="btn btn-secondary"
                  :aria-label="t('common.refresh')"
                  :title="t('common.refresh')"
                  :disabled="drawsLoading"
                  @click="loadDraws()"
                >
                  <Icon name="refresh" size="md" :class="{ 'animate-spin': drawsLoading }" />
                </button>
              </form>
            </div>
            <p v-if="filterError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ filterError }}</p>
            <p v-if="drawsError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ drawsError }}</p>
          </div>
          <DataTable
            v-if="!drawsError"
            :columns="drawColumns"
            :data="draws"
            :loading="drawsLoading"
            :virtualize-threshold="Number.POSITIVE_INFINITY"
          >
            <template #cell-user_id="{ row }">
              <span class="font-mono text-sm">{{ row.user_id }}</span>
            </template>
            <template #cell-username="{ row }">
              <span class="whitespace-nowrap">{{ row.username || '—' }}</span>
            </template>
            <template #cell-email="{ row }">
              <span class="whitespace-nowrap">{{ row.email || '—' }}</span>
            </template>
            <template #cell-source="{ row }">
              <span :class="['badge', row.source === 'free' ? 'badge-primary' : 'badge-gray']">
                {{ t('admin.lottery.source.' + row.source) }}
              </span>
              <p v-if="row.source_redeem_total != null && row.source_redeem_draw_number != null" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.lottery.source.redeemTotal', { number: row.source_redeem_draw_number, total: formatLotteryAmount(row.source_redeem_total) }) }}
              </p>
            </template>
            <template #cell-prize_name="{ row }">
              <span class="block max-w-72 whitespace-normal break-words">{{ row.prize_name }}</span>
            </template>
            <template #cell-prize_value="{ row }">
              <span class="tabular-nums">{{ formatLotteryAmount(row.prize_value) }}</span>
            </template>
            <template #cell-created_at="{ row }">
              <time :datetime="row.created_at" class="whitespace-nowrap">{{ formatDateTime(row.created_at) }}</time>
            </template>
            <template #empty>
              <EmptyState :title="t('admin.lottery.noDraws')" />
            </template>
          </DataTable>
          <div v-if="!drawsError && drawPage.total > 0" class="p-4">
            <Pagination
              :page="drawPage.page"
              :page-size="drawPage.pageSize"
              :total="drawPage.total"
              @update:page="loadDraws($event)"
              @update:pageSize="loadDraws(1, $event)"
            />
          </div>
        </section>

        <LotteryActivityDialog
          v-if="showEditor"
          :activity="activity"
          @close="showEditor = false"
          @saved="handleActivitySaved"
        />
        <LotteryPrizeDialog
          v-if="showPrizeEditor"
          :activity-id="activity.id"
          :prize="editingPrize"
          @close="showPrizeEditor = false"
          @saved="handlePrizeSaved"
        />
        <ConfirmDialog
          :show="showCloseConfirmation"
          :title="t('admin.lottery.close')"
          :message="t('admin.lottery.confirmClose')"
          :confirm-text="t('admin.lottery.confirmCloseAction')"
          danger
          @cancel="showCloseConfirmation = false"
          @confirm="changeStatus('closed')"
        />
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, reactive, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEventBus, useTimestamp } from '@vueuse/core'
import { adminAPI } from '@/api/admin'
import type { LotteryActivity, LotteryActivityStatus, LotteryAdminDrawRecord, LotteryPrize } from '@/api/admin/lottery'
import { lotteryEntryChanged } from '@/api/lottery'
import LotteryActivityDialog from '@/components/admin/lottery/LotteryActivityDialog.vue'
import LotteryPrizeDialog from '@/components/admin/lottery/LotteryPrizeDialog.vue'
import {
  fitsFreePrizeLimit,
  formatLotteryAmount,
  lotteryActivityState,
  lotteryStatusBadge
} from '@/components/admin/lottery/display'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime, formatDateTimeToMinute } from '@/utils/format'

const props = defineProps<{ id: string }>()
const { t } = useI18n()
const appStore = useAppStore()
const now = useTimestamp({ interval: 30_000 })
const lotteryEntryEvents = useEventBus(lotteryEntryChanged)

const activity = ref<LotteryActivity>()
const activityState = computed(() => activity.value && lotteryActivityState(activity.value, now.value))
const beforeActivityEnd = computed(() => activity.value && now.value < Date.parse(activity.value.ends_at))
const canEditPrizes = computed(() => activity.value && (activity.value.status !== 'closed' || beforeActivityEnd.value))
const activationLabel = computed(() => {
  if (!beforeActivityEnd.value) return null
  switch (activity.value?.status) {
    case 'draft': return 'admin.lottery.activate'
    case 'paused': return 'admin.lottery.resume'
    case 'closed': return 'admin.lottery.reopen'
    default: return null
  }
})
const prizes = ref<LotteryPrize[]>([])
const activityLoading = ref(true)
const activityError = ref('')
const showEditor = ref(false)
const showPrizeEditor = ref(false)
const editingPrize = ref<LotteryPrize>()
const showCloseConfirmation = ref(false)
const pendingStatusRequest = shallowRef<Promise<LotteryActivity>>()
const controlsBusy = computed(() => activityLoading.value || !!pendingStatusRequest.value)
let activityRequest: AbortController | undefined

const draws = ref<LotteryAdminDrawRecord[]>([])
const drawsLoading = ref(true)
const drawsError = ref('')
const userFilterInput = ref('')
const appliedUserId = ref('')
const filterError = ref('')
const drawPage = reactive({ page: 1, pageSize: getPersistedPageSize(), total: 0 })
let drawsRequest: AbortController | undefined

const prizeColumns = computed(() => {
  const columns = [
    { key: 'name', label: t('admin.lottery.prize.name') },
    { key: 'value', label: t('admin.lottery.prize.value') },
    { key: 'pool', label: t('admin.lottery.prize.drawPool') },
    { key: 'weight', label: t('admin.lottery.prize.weight') },
    { key: 'stock', label: t('admin.lottery.prize.remainingStock') },
    { key: 'sort_order', label: t('admin.lottery.prize.sortOrder') },
    { key: 'enabled', label: t('admin.lottery.columns.status') }
  ]
  if (canEditPrizes.value) columns.push({ key: 'actions', label: t('common.actions') })
  return columns
})
const drawColumns = computed(() => [
  { key: 'user_id', label: t('admin.lottery.columns.user') },
  { key: 'username', label: t('admin.lottery.columns.username') },
  { key: 'email', label: t('admin.lottery.columns.email') },
  { key: 'source', label: t('admin.lottery.columns.source') },
  { key: 'prize_name', label: t('admin.lottery.columns.prize') },
  { key: 'prize_value', label: t('admin.lottery.columns.value') },
  { key: 'created_at', label: t('admin.lottery.columns.createdAt') }
])

function isFreePrize(prize: LotteryPrize) {
  return activity.value && fitsFreePrizeLimit(prize.value, activity.value.free_prize_max_value)
}

const hasAvailableFreePrize = computed(() =>
  prizes.value.some((prize) => prize.enabled && (prize.kind === 'no_prize' || prize.available > 0) && isFreePrize(prize))
)

async function loadActivity() {
  activityRequest?.abort()
  const id = Number(props.id)
  const request = new AbortController()
  activityRequest = request
  activityLoading.value = true
  activityError.value = ''
  if (!Number.isSafeInteger(id) || id <= 0) {
    activityLoading.value = false
    activityError.value = t('admin.lottery.errors.LOTTERY_NOT_FOUND')
    return
  }
  try {
    const result = await adminAPI.lottery.getById(id, { signal: request.signal })
    if (request.signal.aborted) return
    const initialLoad = !activity.value
    activity.value = result.activity
    prizes.value = result.prizes
    if (initialLoad) void loadDraws()
  } catch (error) {
    if (!request.signal.aborted) {
      activityError.value = extractI18nErrorMessage(error, t, 'admin.lottery.errors', t('admin.lottery.failedToLoadDetail'))
    }
  } finally {
    if (!request.signal.aborted) activityLoading.value = false
  }
}

function refreshActivity() {
  if (activity.value) void loadDraws()
  void loadActivity()
}

async function loadDraws(page = drawPage.page, pageSize = drawPage.pageSize) {
  if (!activity.value) return
  drawsRequest?.abort()
  const request = new AbortController()
  drawsRequest = request
  drawsLoading.value = true
  drawsError.value = ''
  try {
    const result = await adminAPI.lottery.listDraws(activity.value.id, page, pageSize, {
      userId: appliedUserId.value || undefined,
      signal: request.signal
    })
    if (request.signal.aborted) return
    draws.value = result.items
    Object.assign(drawPage, { page: result.page, pageSize: result.page_size, total: result.total })
  } catch (error) {
    if (!request.signal.aborted) {
      drawsError.value = extractI18nErrorMessage(error, t, 'admin.lottery.errors', t('admin.lottery.failedToLoadDraws'))
    }
  } finally {
    if (!request.signal.aborted) drawsLoading.value = false
  }
}

function applyUserFilter() {
  const userId = userFilterInput.value.trim()
  if (userId && (!/^[0-9]{1,19}$/.test(userId) || BigInt(userId) === 0n || BigInt(userId) > 9_223_372_036_854_775_807n)) {
    filterError.value = t('admin.lottery.invalidUserId')
    return
  }
  filterError.value = ''
  appliedUserId.value = userId
  draws.value = []
  drawPage.page = 1
  drawPage.total = 0
  void loadDraws()
}

function clearUserFilter() {
  userFilterInput.value = ''
  applyUserFilter()
}

function handleActivitySaved(saved: LotteryActivity) {
  activity.value = saved
  showEditor.value = false
  lotteryEntryEvents.emit()
  appStore.showSuccess(t('admin.lottery.updateSuccess'))
}

function openPrizeEditor(prize?: LotteryPrize) {
  editingPrize.value = prize
  showPrizeEditor.value = true
}

function handlePrizeSaved(prize: LotteryPrize) {
  showPrizeEditor.value = false
  prizes.value = [...prizes.value.filter((existing) => existing.id !== prize.id), prize]
    .sort((a, b) => a.sort_order - b.sort_order || a.id - b.id)
  appStore.showSuccess(t(editingPrize.value ? 'admin.lottery.prizeUpdateSuccess' : 'admin.lottery.prizeCreateSuccess'))
}

async function changeStatus(status: Exclude<LotteryActivityStatus, 'draft'>) {
  if (!activity.value || controlsBusy.value) return
  showCloseConfirmation.value = false
  const request = adminAPI.lottery.setStatus(activity.value.id, status)
  pendingStatusRequest.value = request
  try {
    const result = await request
    lotteryEntryEvents.emit()
    if (pendingStatusRequest.value !== request) return
    activity.value = result
    appStore.showSuccess(t('admin.lottery.statusUpdateSuccess'))
  } catch (error) {
    if (pendingStatusRequest.value === request) {
      appStore.showError(extractI18nErrorMessage(error, t, 'admin.lottery.errors', t('admin.lottery.failedToUpdateStatus')))
    }
  } finally {
    if (pendingStatusRequest.value === request) pendingStatusRequest.value = undefined
  }
}

watch(() => props.id, (_id, _previousId, onCleanup) => {
  activity.value = undefined
  prizes.value = []
  showEditor.value = false
  showPrizeEditor.value = false
  showCloseConfirmation.value = false
  draws.value = []
  drawsLoading.value = true
  drawsError.value = ''
  filterError.value = ''
  userFilterInput.value = ''
  appliedUserId.value = ''
  Object.assign(drawPage, { page: 1, total: 0 })

  void loadActivity()
  onCleanup(() => {
    activityRequest?.abort()
    drawsRequest?.abort()
    pendingStatusRequest.value = undefined
  })
}, { immediate: true })
</script>
