<template>
  <form class="space-y-4" @submit.prevent="save">
    <div class="flex items-start justify-between gap-4">
      <p class="max-w-3xl text-sm text-white/45">
        Пустое поле не фильтрует. Белый список пускает при совпадении любой строки, чёрный — режет.
      </p>
      <button class="btn btn-primary shrink-0" :disabled="busy">Сохранить списки</button>
    </div>
    <section v-for="item in visibleTypes" :key="item.key" class="card">
      <h3 class="font-display text-lg">{{ item.label }}</h3>
      <p v-if="item.hint" class="mb-3 text-sm text-white/45">{{ item.hint }}</p>
      <div class="grid items-end gap-4 md:grid-cols-2">
        <Field label="Показывать только этим">
          <Multiselect
            v-if="item.key === 'source'"
            class="dsp-multiselect"
            :model-value="picked(white.source)"
            :options="sourceOptions"
            :multiple="true"
            :close-on-select="false"
            :hide-selected="true"
            :clear-on-select="false"
            :preserve-search="true"
            :show-labels="false"
            label="name"
            track-by="id"
            placeholder="Источник"
            @update:model-value="(value: SourceOption[]) => setPicked(white, value)"
          />
          <textarea v-else v-model="white[item.key]" class="input min-h-36 font-mono text-xs" :placeholder="item.placeholder" />
        </Field>
        <Field label="Не показывать этим">
          <Multiselect
            v-if="item.key === 'source'"
            class="dsp-multiselect"
            :model-value="picked(black.source)"
            :options="sourceOptions"
            :multiple="true"
            :close-on-select="false"
            :hide-selected="true"
            :clear-on-select="false"
            :preserve-search="true"
            :show-labels="false"
            label="name"
            track-by="id"
            placeholder="Источник"
            @update:model-value="(value: SourceOption[]) => setPicked(black, value)"
          />
          <textarea v-else v-model="black[item.key]" class="input min-h-36 font-mono text-xs" :placeholder="item.placeholder" />
        </Field>
      </div>
    </section>
  </form>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import Multiselect from 'vue-multiselect'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import type { CampaignList, CampaignTarget, Source } from '@/api/types'
import { LIST_TYPES, campaignBuysInApp } from '@/catalog'
import { compressIPLines } from '@/ip'
import Field from '@/components/Field.vue'

type SourceOption = { id: string; name: string }

const props = defineProps<{ campaignId: string; rows: CampaignList[]; targets: CampaignTarget[] }>()
const buysInApp = computed(() => campaignBuysInApp(props.targets))
const visibleTypes = computed(() => LIST_TYPES.filter((item) => item.key !== 'bundle' || buysInApp.value))
const emit = defineEmits<{ changed: [] }>()
const toast = useToast()
const busy = ref(false)
const white = reactive<Record<string, string>>({})
const black = reactive<Record<string, string>>({})
const sources = ref<Source[]>([])
function sourceName(item: { name?: string; source_id?: string; id: string }) {
  const name = item.name?.trim()
  return name || item.source_id || item.id
}

const sourceOptions = computed(() => {
  const options = sources.value.map((item) => ({ id: item.id, name: sourceName(item) }))
  const known = new Set(options.map((item) => item.id))
  for (const raw of `${white.source || ''}\n${black.source || ''}`.split('\n')) {
    const id = raw.trim()
    if (id && !known.has(id)) options.push({ id, name: id })
  }
  return options
})

onMounted(async () => {
  sources.value = await demand.sources.list()
})

function picked(raw: string | undefined): SourceOption[] {
  const ids = new Set(parse(raw || ''))
  return sourceOptions.value.filter((item) => ids.has(item.id))
}

function setPicked(bucket: Record<string, string>, value: SourceOption[]) {
  bucket.source = value.map((item) => item.id).join('\n')
}

watch(
  () => props.rows,
  (rows) => {
    for (const item of LIST_TYPES) {
      white[item.key] = lines(rows, 'whitelist', item.key)
      black[item.key] = lines(rows, 'blacklist', item.key)
    }
  },
  { immediate: true },
)

function lines(rows: CampaignList[], kind: string, type: string) {
  return rows
    .filter((row) => row.kind === kind && row.type === type)
    .map((row) => row.value)
    .join('\n')
}

function parse(raw: string) {
  return [...new Set(raw.split('\n').map((item) => item.trim()).filter(Boolean))]
}

async function save() {
  busy.value = true
  try {
    let whiteIP: string[]
    let blackIP: string[]
    try {
      whiteIP = compressIPLines(white.ip || '')
      blackIP = compressIPLines(black.ip || '')
    } catch (err) {
      const line = err instanceof Error ? err.message : ''
      toast.error(`IP: «${line}» не адрес и не диапазон`, { position: 'top-right' })
      return
    }
    white.ip = whiteIP.join('\n')
    black.ip = blackIP.join('\n')
    for (const item of LIST_TYPES) {
      const hiddenBundle = item.key === 'bundle' && !buysInApp.value
      const nextWhite = hiddenBundle ? [] : item.key === 'ip' ? whiteIP : parse(white[item.key] || '')
      const nextBlack = hiddenBundle ? [] : item.key === 'ip' ? blackIP : parse(black[item.key] || '')
      await sync(item.key, 'whitelist', nextWhite)
      await sync(item.key, 'blacklist', nextBlack)
    }
    toast.success('Списки сохранены', { position: 'top-right' })
    emit('changed')
  } finally {
    busy.value = false
  }
}

async function sync(type: string, kind: 'whitelist' | 'blacklist', next: string[]) {
  const current = props.rows.filter((row) => row.type === type && row.kind === kind).map((row) => row.value)
  const have = new Set(current)
  const want = new Set(next)
  for (const value of next) {
    if (!have.has(value)) await demand.lists.create({ campaign_id: props.campaignId, kind, type, value })
  }
  for (const value of current) {
    if (!want.has(value)) await demand.lists.remove(props.campaignId, kind, type, value)
  }
}
</script>
