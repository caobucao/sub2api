<template>
  <AppLayout>
    <TablePageLayout>
      <template #actions>
        <div class="flex flex-wrap justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :aria-label="t('common.refresh')"
            :title="t('common.refresh')"
            :disabled="loading"
            @click="loadActivities()"
          >
            <Icon name="refresh" size="md" :class="{ 'animate-spin': loading }" />
          </button>
          <button type="button" class="btn btn-primary" @click="openEditor()">
            <Icon name="plus" size="md" class="mr-1" />
            {{ t('admin.lottery.createActivity') }}
          </button>
        </div>
        <p v-if="loadError" role="alert" class="mt-3 text-sm text-red-600 dark:text-red-400">
          {{ loadError }}
        </p>
      </template>

      <template #table>
        <DataTable :columns="columns" :data="activities" :loading="loading" :actions-count="2">
          <template #cell-name="{ row }">
            <RouterLink
              :to="{ name: 'AdminLotteryDetail', params: { id: row.id } }"
              class="block max-w-72 whitespace-normal break-words font-medium text-primary-600 hover:underline dark:text-primary-400"
            >
              {{ row.name }}
            </RouterLink>
            <p class="mt-1 max-w-72 whitespace-normal break-all font-mono text-xs text-gray-500 dark:text-gray-400">{{ row.slug }}</p>
          </template>
          <template #cell-status="{ row }">
            <span :class="['badge', lotteryStatusBadge[lotteryActivityState(row, now)]]">
              {{ t('admin.lottery.status.' + lotteryActivityState(row, now)) }}
            </span>
          </template>
          <template #cell-window="{ row }">
            <div class="space-y-1 text-xs text-gray-600 dark:text-gray-300">
              <time :datetime="row.starts_at" class="block whitespace-nowrap">
                {{ t('admin.lottery.time.from', { time: formatDateTimeToMinute(row.starts_at) }) }}
              </time>
              <time :datetime="row.ends_at" class="block whitespace-nowrap">
                {{ t('admin.lottery.time.until', { time: formatDateTimeToMinute(row.ends_at) }) }}
              </time>
            </div>
          </template>
          <template #cell-min_redeem_value="{ row }">
            <span class="tabular-nums">{{ formatLotteryAmount(row.min_redeem_value) }}</span>
          </template>
          <template #cell-free_prize_max_value="{ row }">
            <span class="tabular-nums">{{ formatLotteryAmount(row.free_prize_max_value) }}</span>
          </template>
          <template #cell-actions="{ row }">
            <div class="flex items-center gap-2">
              <RouterLink
                :to="{ name: 'AdminLotteryDetail', params: { id: row.id } }"
                class="whitespace-nowrap rounded-lg px-2 py-1.5 text-xs font-medium text-primary-600 hover:bg-primary-50 dark:text-primary-400 dark:hover:bg-primary-900/20"
              >
                {{ t('admin.lottery.manageActivity') }}
              </RouterLink>
              <button
                type="button"
                class="rounded-lg p-1.5 text-gray-500 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-dark-600 dark:hover:text-gray-300"
                :aria-label="t('admin.lottery.editActivity')"
                :title="t('admin.lottery.editActivity')"
                @click="openEditor(row)"
              >
                <Icon name="edit" size="sm" />
              </button>
            </div>
          </template>
          <template #empty>
            <EmptyState
              v-if="!loadError"
              :title="t('admin.lottery.noActivities')"
              :action-text="t('admin.lottery.createActivity')"
              @action="openEditor()"
            />
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.pageSize"
          @update:page="loadActivities($event)"
          @update:pageSize="loadActivities(1, $event)"
        />
      </template>
    </TablePageLayout>

    <LotteryActivityDialog
      v-if="showEditor"
      :activity="editingActivity"
      @close="showEditor = false"
      @saved="handleSaved"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useEventBus, useTimestamp } from '@vueuse/core'
import { adminAPI } from '@/api/admin'
import type { LotteryActivity } from '@/api/admin/lottery'
import { lotteryEntryChanged } from '@/api/lottery'
import LotteryActivityDialog from '@/components/admin/lottery/LotteryActivityDialog.vue'
import { formatLotteryAmount, lotteryActivityState, lotteryStatusBadge } from '@/components/admin/lottery/display'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import Icon from '@/components/icons/Icon.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { useAppStore } from '@/stores'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTimeToMinute } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const now = useTimestamp({ interval: 30_000 })
const lotteryEntryEvents = useEventBus(lotteryEntryChanged)

const columns = computed(() => [
  { key: 'name', label: t('admin.lottery.columns.name') },
  { key: 'status', label: t('admin.lottery.columns.status') },
  { key: 'window', label: t('admin.lottery.columns.time') },
  { key: 'min_redeem_value', label: t('admin.lottery.form.minRedeemValue') },
  { key: 'free_prize_max_value', label: t('admin.lottery.form.freePrizeMaxValue') },
  { key: 'actions', label: t('common.actions') }
])
const activities = ref<LotteryActivity[]>([])
const pagination = reactive({ page: 1, pageSize: getPersistedPageSize(), total: 0 })
const loading = ref(true)
const loadError = ref('')
const showEditor = ref(false)
const editingActivity = ref<LotteryActivity>()
let listRequest: AbortController | undefined

async function loadActivities(page = pagination.page, pageSize = pagination.pageSize) {
  listRequest?.abort()
  const request = new AbortController()
  listRequest = request
  loading.value = true
  loadError.value = ''
  try {
    const result = await adminAPI.lottery.list(page, pageSize, { signal: request.signal })
    if (request.signal.aborted) return
    activities.value = result.items
    Object.assign(pagination, { page: result.page, pageSize: result.page_size, total: result.total })
  } catch (error) {
    if (!request.signal.aborted) {
      loadError.value = extractI18nErrorMessage(error, t, 'admin.lottery.errors', t('admin.lottery.failedToLoad'))
    }
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

function openEditor(activity?: LotteryActivity) {
  editingActivity.value = activity
  showEditor.value = true
}

function handleSaved(activity: LotteryActivity) {
  showEditor.value = false
  if (editingActivity.value) {
    lotteryEntryEvents.emit()
    appStore.showSuccess(t('admin.lottery.updateSuccess'))
    void loadActivities()
  } else {
    appStore.showSuccess(t('admin.lottery.createSuccess'))
    void router.push({ name: 'AdminLotteryDetail', params: { id: activity.id } })
  }
}

onMounted(() => loadActivities())
onBeforeUnmount(() => listRequest?.abort())
</script>
