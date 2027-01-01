<template>
  <BaseDialog
    :show="true"
    :title="prize ? t('admin.lottery.prize.edit') : t('admin.lottery.prize.add')"
    :show-close-button="!saving"
    @close="close"
  >
    <form id="lottery-prize-form" @submit.prevent="save">
      <fieldset :disabled="saving" class="space-y-4">
        <div>
          <label for="lottery-prize-name" class="input-label">{{ t('admin.lottery.prize.name') }}</label>
          <input id="lottery-prize-name" v-model.trim="form.name" class="input" maxlength="120" required />
        </div>
        <div>
          <label for="lottery-prize-kind" class="input-label">{{ t('admin.lottery.prize.kind') }}</label>
          <Select
            id="lottery-prize-kind"
            v-model="form.kind"
            :options="kindOptions"
            :aria-label="t('admin.lottery.prize.kind')"
            :disabled="saving || awarded > 0"
          />
          <p v-if="awarded > 0" class="input-hint">{{ t('admin.lottery.prize.awardedLock') }}</p>
        </div>
        <div v-if="form.kind === 'balance'" class="grid gap-4 sm:grid-cols-2">
          <div>
            <label for="lottery-prize-value" class="input-label">{{ t('admin.lottery.prize.value') }} ($)</label>
            <input
              id="lottery-prize-value"
              v-model.trim="form.value"
              inputmode="decimal"
              class="input"
              :pattern="lotteryAmountPattern"
              :disabled="awarded > 0"
              required
            />
            <p class="input-hint">{{ t('admin.lottery.prize.valueHint') }}</p>
          </div>
          <div>
            <label for="lottery-prize-stock" class="input-label">{{ t('admin.lottery.prize.stockTotal') }}</label>
            <input
              id="lottery-prize-stock"
              v-model.number="form.stock_total"
              type="number"
              class="input"
              :min="awarded"
              :max="Number.MAX_SAFE_INTEGER"
              step="1"
              required
            />
            <p v-if="prize" class="input-hint">{{ t('admin.lottery.prize.stockHint', { awarded }) }}</p>
          </div>
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label for="lottery-prize-weight" class="input-label">{{ t('admin.lottery.prize.weight') }}</label>
            <input
              id="lottery-prize-weight"
              v-model.number="form.weight"
              type="number"
              class="input"
              min="1"
              max="1000000"
              step="1"
              required
            />
            <p class="input-hint">{{ t('admin.lottery.prize.weightHint') }}</p>
          </div>
          <div>
            <label for="lottery-prize-order" class="input-label">{{ t('admin.lottery.prize.sortOrder') }}</label>
            <input
              id="lottery-prize-order"
              v-model.number="form.sort_order"
              type="number"
              class="input"
              min="-2147483648"
              max="2147483647"
              step="1"
              required
            />
          </div>
        </div>
        <div class="flex items-center justify-between gap-3">
          <label for="lottery-prize-enabled" class="text-sm font-medium text-gray-700 dark:text-gray-300">
            {{ t('admin.lottery.prize.enabled') }}
          </label>
          <Toggle id="lottery-prize-enabled" v-model="form.enabled" />
        </div>
      </fieldset>
      <p v-if="error" role="alert" class="mt-4 text-sm text-red-600 dark:text-red-400">{{ error }}</p>
    </form>
    <template #footer>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="close">
          {{ t('common.cancel') }}
        </button>
        <button type="submit" form="lottery-prize-form" class="btn btn-primary" :disabled="saving">
          {{ saving ? t('common.saving') : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { LotteryPrize, LotteryPrizeKind } from '@/api/admin/lottery'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { isLotteryAmount, lotteryAmountPattern } from './display'

const props = defineProps<{ activityId: number; prize?: LotteryPrize }>()
const emit = defineEmits<{ close: []; saved: [prize: LotteryPrize] }>()
const { t } = useI18n()

const prize = props.prize
const awarded = prize?.awarded ?? 0
const kindOptions = computed(() => [
  { value: 'balance', label: t('admin.lottery.prize.balance') },
  { value: 'no_prize', label: t('admin.lottery.prize.noPrize') }
])
const form = reactive({
  name: prize?.name ?? '',
  kind: prize?.kind ?? 'balance' as LotteryPrizeKind,
  value: prize?.kind === 'balance' ? prize.value : '',
  stock_total: prize?.stock_total ?? 0,
  weight: prize?.weight ?? 1,
  sort_order: prize?.sort_order ?? 0,
  enabled: prize?.enabled ?? true
})
const saving = ref(false)
const error = ref('')

function close() {
  if (!saving.value) emit('close')
}

async function save() {
  if (saving.value) return
  error.value = ''
  const isBalance = form.kind === 'balance'
  const value = isBalance ? form.value : '0'
  const stock = isBalance ? form.stock_total : 0
  if (!isLotteryAmount(value, !isBalance)) {
    error.value = t('admin.lottery.prize.positiveAmount')
    return
  }
  if (isBalance && (!Number.isSafeInteger(stock) || stock < awarded)) {
    error.value = t('admin.lottery.errors.LOTTERY_STOCK_BELOW_AWARDED')
    return
  }

  const request = { ...form, value, stock_total: stock }
  saving.value = true
  try {
    const saved = prize
      ? await adminAPI.lottery.updatePrize(props.activityId, prize.id, request)
      : await adminAPI.lottery.createPrize(props.activityId, request)
    emit('saved', saved)
  } catch (err) {
    error.value = extractI18nErrorMessage(err, t, 'admin.lottery.errors', t('admin.lottery.failedToSavePrize'))
  } finally {
    saving.value = false
  }
}
</script>
