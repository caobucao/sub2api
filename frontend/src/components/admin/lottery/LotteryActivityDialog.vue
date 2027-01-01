<template>
  <BaseDialog
    :show="true"
    :title="activity ? t('admin.lottery.editActivity') : t('admin.lottery.createActivity')"
    :show-close-button="!saving"
    @close="close"
  >
    <form id="lottery-activity-form" @submit.prevent="save">
      <fieldset :disabled="saving" class="space-y-4">
        <div>
          <label for="lottery-name" class="input-label">{{ t('admin.lottery.form.name') }}</label>
          <input id="lottery-name" v-model.trim="form.name" class="input" maxlength="120" required />
        </div>
        <div>
          <label for="lottery-slug" class="input-label">{{ t('admin.lottery.form.slug') }}</label>
          <input
            id="lottery-slug"
            v-model.trim="form.slug"
            class="input font-mono"
            maxlength="64"
            pattern="[a-z0-9][a-z0-9\-]{0,63}"
            :placeholder="t('admin.lottery.form.slugPlaceholder')"
            :disabled="rulesLocked"
            required
          />
          <p v-if="!rulesLocked" class="input-hint">{{ t('admin.lottery.form.activitySlugInvalid') }}</p>
        </div>
        <div>
          <label for="lottery-activity-url" class="input-label">{{ t('admin.lottery.form.activityUrl') }}</label>
          <input
            id="lottery-activity-url"
            v-model.trim="form.activity_url"
            class="input"
            inputmode="url"
            autocomplete="off"
            maxlength="2048"
            placeholder="/newyear-2027/recap.html"
          />
          <p class="input-hint">{{ t('admin.lottery.form.activityUrlHint') }}</p>
        </div>
        <div>
          <label for="lottery-description" class="input-label">{{ t('admin.lottery.form.description') }}</label>
          <textarea id="lottery-description" v-model.trim="form.description" class="input" rows="3" maxlength="10000" />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="min-w-0">
            <label for="lottery-starts-at" class="input-label">{{ t('admin.lottery.form.startsAt') }}</label>
            <input
              id="lottery-starts-at"
              v-model="form.starts_at"
              type="datetime-local"
              class="input"
              max="9999-12-31T23:59"
              :disabled="rulesLocked"
              required
            />
          </div>
          <div class="min-w-0">
            <label for="lottery-ends-at" class="input-label">{{ t('admin.lottery.form.endsAt') }}</label>
            <input
              id="lottery-ends-at"
              v-model="form.ends_at"
              type="datetime-local"
              class="input"
              max="9999-12-31T23:59"
              :disabled="rulesLocked"
              required
            />
          </div>
        </div>
        <p class="input-hint">{{ t('admin.lottery.form.timezone', { timezone }) }}</p>
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label for="lottery-threshold" class="input-label">{{ t('admin.lottery.form.minRedeemValue') }} ($)</label>
            <input
              id="lottery-threshold"
              v-model.trim="form.min_redeem_value"
              inputmode="decimal"
              class="input"
              :pattern="lotteryAmountPattern"
              :disabled="rulesLocked"
              required
            />
            <p class="input-hint">{{ t('admin.lottery.form.minRedeemValueHint') }}</p>
          </div>
          <div>
            <label for="lottery-free-limit" class="input-label">{{ t('admin.lottery.form.freePrizeMaxValue') }} ($)</label>
            <input
              id="lottery-free-limit"
              v-model.trim="form.free_prize_max_value"
              inputmode="decimal"
              class="input"
              :pattern="lotteryAmountPattern"
              :disabled="rulesLocked"
              required
            />
            <p class="input-hint">{{ t('admin.lottery.form.freePrizeMaxValueHint') }}</p>
          </div>
        </div>
        <p v-if="rulesLocked" class="input-hint">{{ t('admin.lottery.form.rulesLocked') }}</p>
      </fieldset>
      <p v-if="error" role="alert" class="mt-4 text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    </form>
    <template #footer>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="close">
          {{ t('common.cancel') }}
        </button>
        <button type="submit" form="lottery-activity-form" class="btn btn-primary" :disabled="saving">
          {{ saving ? t('common.saving') : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { LotteryActivity } from '@/api/admin/lottery'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTimeLocalInput, getBrowserTimeZone, parseDateTimeLocalInput } from '@/utils/format'
import { isLotteryAmount, lotteryAmountPattern } from './display'

const props = defineProps<{ activity?: LotteryActivity }>()
const emit = defineEmits<{ close: []; saved: [activity: LotteryActivity] }>()
const { t } = useI18n()

const activity = props.activity
const timezone = getBrowserTimeZone()
const rulesLocked = activity !== undefined && activity.status !== 'draft'
const initialStartsAt = activity ? formatDateTimeLocalInput(Date.parse(activity.starts_at) / 1000) : ''
const initialEndsAt = activity ? formatDateTimeLocalInput(Date.parse(activity.ends_at) / 1000) : ''
const form = reactive({
  name: activity?.name ?? '',
  slug: activity?.slug ?? '',
  activity_url: activity?.activity_url ?? '',
  description: activity?.description ?? '',
  starts_at: initialStartsAt,
  ends_at: initialEndsAt,
  min_redeem_value: activity?.min_redeem_value ?? '100',
  free_prize_max_value: activity?.free_prize_max_value ?? '0.30'
})
const saving = ref(false)
const error = ref('')

function close() {
  if (!saving.value) emit('close')
}

function normalizeTimestamp(input: string, initial: string, original?: string): string {
  // Preserve the exact backend timestamp when the minutes shown in the form were left alone.
  if (original && input === initial) return original
  const seconds = parseDateTimeLocalInput(input)
  return seconds === null ? '' : new Date(seconds * 1000).toISOString()
}

async function save() {
  if (saving.value) return
  error.value = ''
  const startsAt = normalizeTimestamp(form.starts_at, initialStartsAt, activity?.starts_at)
  const endsAt = normalizeTimestamp(form.ends_at, initialEndsAt, activity?.ends_at)
  const datesChanged = startsAt !== activity?.starts_at || endsAt !== activity?.ends_at
  if (!startsAt || !endsAt) {
    error.value = t('admin.lottery.form.dateRequired')
    return
  }
  if (datesChanged && Date.parse(endsAt) <= Date.parse(startsAt)) {
    error.value = t('admin.lottery.form.dateOrder')
    return
  }
  if (!isLotteryAmount(form.min_redeem_value, false)) {
    error.value = t('admin.lottery.form.thresholdPositive')
    return
  }
  if (!isLotteryAmount(form.free_prize_max_value, true)) {
    error.value = t('admin.lottery.form.amountFormat')
    return
  }

  const request = { ...form, starts_at: startsAt, ends_at: endsAt }
  saving.value = true
  try {
    const saved = activity
      ? await adminAPI.lottery.update(activity.id, request)
      : await adminAPI.lottery.create(request)
    emit('saved', saved)
  } catch (err) {
    error.value = extractI18nErrorMessage(err, t, 'admin.lottery.errors', t('admin.lottery.failedToSave'))
  } finally {
    saving.value = false
  }
}
</script>
