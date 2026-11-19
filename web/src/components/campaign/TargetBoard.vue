<template>
  <form class="grid gap-4 lg:grid-cols-2" @submit.prevent="save">
    <p class="lg:col-span-2 max-w-3xl text-sm text-white/45">
      Пустой список — без ограничения. «Только выбранным» — include, «всем, кроме выбранных» — exclude. Изменения записываются по кнопке «Сохранить».
    </p>
    <section v-for="dim in dims" :key="dim.key" class="card space-y-3">
      <div>
        <h3 class="font-display text-lg">{{ dim.label }}</h3>
        <p class="text-sm text-white/45">{{ dim.hint }}</p>
      </div>
      <Field label="Кому показывать">
        <select v-model="mode[dim.key]" class="input" :disabled="busy">
          <option value="include">Только выбранным</option>
          <option value="exclude">Всем, кроме выбранных</option>
        </select>
      </Field>
      <Field :label="mode[dim.key] === 'exclude' ? 'Кого исключить' : 'Кого оставить'">
        <Multiselect
          class="dsp-multiselect"
          :model-value="picked(dim)"
          :options="dim.options"
          :multiple="true"
          :close-on-select="false"
          :clear-on-select="false"
          :preserve-search="true"
          :show-labels="false"
          :disabled="busy || !dim.options.length"
          label="name"
          track-by="id"
          :placeholder="dim.options.length ? 'Все' : 'Список ещё не подключён'"
          @update:model-value="(value: TargetOption[]) => setPicked(dim, value)"
        />
      </Field>
    </section>
    <div class="lg:col-span-2 flex justify-end">
      <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : 'Сохранить' }}</button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import Multiselect from 'vue-multiselect'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import type { CampaignTarget, Format } from '@/api/types'
import { targetDimensions, type TargetDimension, type TargetOption } from '@/catalog'
import Field from '@/components/Field.vue'

const props = defineProps<{ campaignId: string; format: Format; targets: CampaignTarget[] }>()
const emit = defineEmits<{ changed: [] }>()
const toast = useToast()

const busy = ref(false)
const mode = reactive<Record<string, 'include' | 'exclude'>>({})
const selected = reactive<Record<string, number[]>>({})
const dims = computed(() => targetDimensions(props.format))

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

function picked(dim: TargetDimension): TargetOption[] {
  const ids = new Set(selected[dim.key] || [])
  return dim.options.filter((item) => ids.has(item.id))
}

function setPicked(dim: TargetDimension, next: TargetOption[] | null) {
  selected[dim.key] = (next || []).map((item) => item.id)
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
