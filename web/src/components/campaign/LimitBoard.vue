<template>
  <form class="card grid items-end gap-4 sm:grid-cols-2" @submit.prevent="save">
    <p class="sm:col-span-2 text-sm text-white/45">Оставьте поле пустым, если ограничения нет. Деньги — это сумма, показы и клики — сколько раз.</p>
    <p v-if="usage?.stopped" class="sm:col-span-2 text-sm text-amber-200">На этом сервере кампания остановлена: лимит выбран.</p>
    <Field v-for="kind in LIMITS" :key="kind" :label="LIMIT_LABEL[kind]">
      <input v-model="draft[kind]" class="input" inputmode="numeric" placeholder="без лимита" />
      <p v-if="lineOf(kind)" class="mt-1.5 font-mono text-xs text-white/55">{{ lineOf(kind) }}</p>
    </Field>
    <div class="sm:col-span-2 flex justify-end">
      <button class="btn btn-primary" :disabled="busy">Сохранить лимиты</button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import type { BudgetCounter, BudgetSnapshot, CampaignLimit } from '@/api/types'
import { LIMIT_LABEL, LIMITS, limitUsageLine } from '@/catalog'
import Field from '@/components/Field.vue'

const props = defineProps<{ campaignId: string; limits: CampaignLimit[] }>()
const emit = defineEmits<{ changed: [] }>()
const toast = useToast()
const busy = ref(false)
const usage = ref<BudgetSnapshot | null>(null)
const draft = reactive<Record<string, string>>({})

watch(
  () => props.limits,
  (rows) => {
    for (const kind of LIMITS) {
      const row = rows.find((item) => item.limit_type === kind)
      draft[kind] = row ? String(row.limit_value) : ''
    }
  },
  { immediate: true },
)

watch(
  () => [props.campaignId, props.limits] as const,
  () => {
    void loadUsage()
  },
  { immediate: true },
)

async function loadUsage() {
  try {
    usage.value = await demand.campaigns.budget(props.campaignId)
  } catch {
    usage.value = null
  }
}

function counterOf(kind: string): BudgetCounter | undefined {
  return usage.value?.counters?.find((item) => item.kind === kind)
}

function lineOf(kind: string): string {
  const row = counterOf(kind)
  if (!row) return ''
  return limitUsageLine(kind, row.used, row.held)
}

async function save() {
  busy.value = true
  try {
    for (const kind of LIMITS) {
      const raw = draft[kind].trim()
      const row = props.limits.find((item) => item.limit_type === kind)
      if (!raw) {
        if (row) await demand.limits.remove(row.id)
        continue
      }
      const value = Number(raw)
      if (!Number.isFinite(value) || value < 0) {
        toast.error(`${LIMIT_LABEL[kind]}: нужно число от 0`, { position: 'top-right' })
        return
      }
      if (!row) await demand.limits.create({ campaign_id: props.campaignId, limit_type: kind, limit_value: value })
      else if (row.limit_value !== value) await demand.limits.update(row.id, value)
    }
    toast.success('Лимиты сохранены', { position: 'top-right' })
    emit('changed')
  } finally {
    busy.value = false
  }
}
</script>
