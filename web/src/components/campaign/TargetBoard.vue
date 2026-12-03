<template>
  <form class="grid gap-4 lg:grid-cols-2" @submit.prevent="save">
    <div class="flex items-start justify-between gap-4 lg:col-span-2">
      <p class="max-w-3xl text-sm text-white/45">
      Пустой список — без ограничения. «Только выбранным» — include, «всем, кроме выбранных» — exclude. Изменения записываются по кнопке «Сохранить».
      </p>
      <button class="btn btn-primary shrink-0" :disabled="busy">{{ busy ? 'Сохранение…' : 'Сохранить' }}</button>
    </div>
    <section v-for="dim in dims" :key="dim.key" class="card space-y-3">
      <div>
        <h3 class="font-display text-lg">{{ dim.label }}</h3>
        <p class="text-sm text-white/45">{{ dim.hint }}</p>
      </div>
      <Field label="Кому показывать">
        <SelectField v-model="mode[dim.key]" :options="modeOptions" :allow-empty="false" :disabled="busy" />
      </Field>
      <Field :label="mode[dim.key] === 'exclude' ? 'Кого исключить' : 'Кого оставить'">
        <TargetSelect
          :model-value="selected[dim.key] || []"
          :options="dim.options"
          :disabled="busy"
          :placeholder="dim.options.length ? 'Все' : 'Пока пусто'"
          @update:model-value="(value) => setPicked(dim, value)"
        />
      </Field>
    </section>
  </form>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import type { CampaignTarget, Format, TargetLists } from '@/api/types'
import { targetDimensions, type TargetDimension, type TargetOption } from '@/catalog'
import Field from '@/components/Field.vue'
import SelectField from '@/components/SelectField.vue'
import TargetSelect from '@/components/TargetSelect.vue'

const modeOptions = [
  { value: 'include', title: 'Только выбранным' },
  { value: 'exclude', title: 'Всем, кроме выбранных' },
]

const props = defineProps<{ campaignId: string; format: Format; targets: CampaignTarget[] }>()
const emit = defineEmits<{ changed: [] }>()
const toast = useToast()

const busy = ref(false)
const mode = reactive<Record<string, 'include' | 'exclude'>>({})
const selected = reactive<Record<string, number[]>>({})
const lists = ref<TargetLists | null>(null)
const dims = computed(() =>
  targetDimensions(props.format).map((dim) => ({
    ...dim,
    options: dim.options.length ? dim.options : optionsOf(dim.key),
  })),
)

const listKeys = [
  'country',
  'isp',
  'carrier',
  'os',
  'os_version',
  'client',
  'device_model',
  'device_lang',
  'client_version',
] as const

function parentAllows(parentKey: string, parentId: number | null | undefined, shared: boolean): boolean {
  const picked = selected[parentKey] || []
  if (!picked.length) return true
  if (parentId == null) return shared
  if ((mode[parentKey] || 'include') === 'exclude') return !picked.includes(parentId)
  return picked.includes(parentId)
}

function kept(key: string, row: { country_id?: number | null; os_id?: number | null; browser_id?: number | null }): boolean {
  if (key === 'isp' || key === 'carrier') return parentAllows('country', row.country_id, true)
  if (key === 'os_version') return parentAllows('os', row.os_id, false)
  if (key === 'client_version') return parentAllows('client', row.browser_id, false)
  return true
}

function optionsOf(key: string): TargetOption[] {
  if (!lists.value || !listKeys.includes(key as (typeof listKeys)[number])) return []
  return (lists.value[key as (typeof listKeys)[number]] || []).filter((row) => kept(key, row))
}

function pruneChildren() {
  if (!lists.value) return
  for (const key of ['isp', 'carrier', 'os_version', 'client_version'] as const) {
    const allowed = new Set(optionsOf(key).map((item) => item.id))
    const current = selected[key] || []
    const next = current.filter((id) => allowed.has(id))
    if (next.length !== current.length) selected[key] = next
  }
}

onMounted(async () => {
  try {
    lists.value = await demand.targetLists.list()
  } catch (error) {
    toast.error(error instanceof Error ? error.message : 'Списки таргетов не загрузились', { position: 'top-right' })
  }
})

function load(rows: CampaignTarget[]) {
  for (const dim of dims.value) {
    const mine = rows.filter((item) => item.dimension === dim.key)
    const excluded = mine.filter((item) => item.is_exclude)
    const included = mine.filter((item) => !item.is_exclude)
    if (excluded.length && !included.length) {
      mode[dim.key] = 'exclude'
      selected[dim.key] = excluded.map((item) => item.target_flag)
    } else {
      mode[dim.key] = 'include'
      selected[dim.key] = included.map((item) => item.target_flag)
    }
  }
}

watch(
  () => props.targets,
  (rows) => {
    if (!busy.value) load(rows)
  },
  { immediate: true },
)

watch(
  () => [
    lists.value,
    mode.country,
    mode.os,
    mode.client,
    ...(selected.country || []),
    ...(selected.os || []),
    ...(selected.client || []),
  ],
  () => pruneChildren(),
)

function setPicked(dim: TargetDimension, next: number[]) {
  selected[dim.key] = next
}

async function save() {
  busy.value = true
  try {
    for (const dim of dims.value) {
      if (!dim.options.length) continue
      const side = mode[dim.key] === 'exclude'
      const want = new Set(selected[dim.key] || [])
      const current = props.targets.filter((item) => item.dimension === dim.key)
      for (const row of current) {
        if (row.is_exclude !== side || !want.has(row.target_flag)) {
          await demand.targets.remove(props.campaignId, dim.key, row.target_flag)
        }
      }
      for (const id of want) {
        if (!current.some((item) => item.target_flag === id && item.is_exclude === side)) {
          await demand.targets.create({
            campaign_id: props.campaignId,
            dimension: dim.key,
            target_flag: id,
            is_exclude: side,
          })
        }
      }
    }
    toast.success('Таргеты сохранены', { position: 'top-right' })
    emit('changed')
  } finally {
    busy.value = false
  }
}
</script>
