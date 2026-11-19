<template>
  <div>
    <PageHeader v-if="creative && campaign" kicker="Креатив" :title="creative.target_url" :subtitle="creative.id">
      <StatusPill :status="creative.status" />
      <router-link :to="`/campaigns/${campaign.id}/creatives/${creative.id}/edit`" class="btn btn-primary">Изменить</router-link>
      <router-link :to="`/campaigns/${campaign.id}`" class="btn btn-ghost">К кампании</router-link>
      <button class="btn btn-danger" @click="remove">Удалить</button>
    </PageHeader>
    <p v-else-if="loading" class="text-sm text-white/45">Загрузка…</p>
    <EmptyNote v-else-if="error">{{ error }}</EmptyNote>
    <EmptyNote v-else>Креатив не найден.</EmptyNote>

    <template v-if="creative && campaign">
      <section class="card mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Meta label="Формат" :value="FORMAT_LABEL[campaign.format]" />
        <Meta label="Вес" :value="String(creative.weight)" />
        <Meta label="Старт" :value="when(creative.start_at)" />
        <Meta label="Конец" :value="when(creative.end_at)" />
        <Meta label="Сайты рекламодателя" :value="(creative.adomain || []).join(', ') || '—'" />
      </section>

      <template v-if="campaign.format === 'native'">
        <section class="mb-8">
          <h2 class="mb-1 font-display text-xl">Ассеты</h2>
          <p class="mb-3 text-sm text-white/45">Обязательный ассет уходит в ответ. Kind берётся из выбранного кода.</p>
          <form class="card mb-3 grid gap-3" @submit.prevent="addAsset">
            <div class="grid items-end gap-3 sm:grid-cols-3">
              <Field label="Код">
                <select v-model="asset.asset_type_id" class="input" required>
                  <option disabled value="">Выберите</option>
                  <option v-for="item in types" :key="item.id" :value="item.id">
                    {{ item.code }} · {{ item.name }} · {{ item.kind }}{{ item.auction_id ? '' : ' · IAB' }}
                  </option>
                </select>
              </Field>
              <Field label="Позиция">
                <input v-model.number="asset.position" class="input" type="number" min="0" />
              </Field>
              <label class="flex items-end gap-2 pb-2 text-sm">
                <input v-model="asset.required" class="chk" type="checkbox" />
                Обязательный
              </label>
            </div>
            <Field v-if="selected && textKind" label="Текст">
              <textarea v-model="asset.text_value" class="input min-h-20" required />
            </Field>
            <Field v-else-if="selected && numberKind" label="Число">
              <input v-model="asset.number_value" class="input" required />
            </Field>
            <template v-else-if="selected && imageKind">
              <Field label="Image URL">
                <input v-model="asset.image_url" class="input" required />
              </Field>
              <div class="grid items-end gap-3 sm:grid-cols-3">
                <Field label="Ширина">
                  <input v-model.number="asset.image_width" class="input" type="number" min="1" required />
                </Field>
                <Field label="Высота">
                  <input v-model.number="asset.image_height" class="input" type="number" min="1" required />
                </Field>
                <Field label="MIME">
                  <input v-model="asset.mime_type" class="input" />
                </Field>
              </div>
            </template>
            <Field v-else-if="selected?.kind === 'video'" label="VAST URL">
              <input v-model="asset.vast_url" class="input" type="url" required />
            </Field>
            <div class="flex justify-end">
              <button class="btn btn-primary" :disabled="busy || !types.length">Добавить ассет</button>
            </div>
          </form>
          <EmptyNote v-if="!assets.length">Ассетов нет.</EmptyNote>
          <div v-else class="card overflow-hidden p-0">
            <table class="w-full text-sm">
              <tbody>
                <tr v-for="item in assets" :key="item.id" class="border-t border-white/5 first:border-t-0">
                  <td class="px-4 py-3">
                    <p>{{ item.kind }} · позиция {{ item.position }}{{ item.required ? ' · обязательный' : '' }}</p>
                    <p class="mt-1 break-all text-white/50">{{ assetPreview(item) }}</p>
                  </td>
                  <td class="px-4 py-3 text-right">
                    <button class="btn btn-danger py-1.5 text-xs" @click="removeAsset(item.id)">Удалить</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section>
          <h2 class="mb-3 font-display text-xl">Трекеры показа</h2>
          <form class="card mb-3 grid items-end gap-3 sm:grid-cols-4" @submit.prevent="addTracker">
            <Field label="Событие">
              <select v-model.number="tracker.event" class="input">
                <option v-for="code in [1, 2, 3, 4]" :key="code" :value="code">{{ EVENT_LABEL[code] }}</option>
              </select>
            </Field>
            <Field label="Метод">
              <select v-model.number="tracker.method" class="input">
                <option :value="1">{{ METHOD_LABEL[1] }}</option>
                <option :value="2">{{ METHOD_LABEL[2] }}</option>
              </select>
            </Field>
            <Field label="URL">
              <input v-model="tracker.url" class="input" type="url" required />
            </Field>
            <div class="flex items-end">
              <button class="btn btn-primary w-full" :disabled="busy">Добавить</button>
            </div>
          </form>
          <EmptyNote v-if="!trackers.length">Трекеров нет.</EmptyNote>
          <div v-else class="card overflow-hidden p-0">
            <table class="w-full text-sm">
              <tbody>
                <tr v-for="item in trackers" :key="item.id" class="border-t border-white/5 first:border-t-0">
                  <td class="px-4 py-3">{{ EVENT_LABEL[item.event] || item.event }} · {{ METHOD_LABEL[item.method] || item.method }}</td>
                  <td class="px-4 py-3 break-all text-white/60">{{ item.url }}</td>
                  <td class="px-4 py-3 text-right">
                    <button class="btn btn-danger py-1.5 text-xs" @click="removeTracker(item.id)">Удалить</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { demand, findCampaign, findCreative } from '@/api/demand'
import type { Campaign, Creative, NativeAsset, NativeAssetType, NativeEventtracker } from '@/api/types'
import { EVENT_LABEL, FORMAT_LABEL, IMAGE_KINDS, METHOD_LABEL, NUMBER_KINDS, TEXT_KINDS, when } from '@/catalog'
import EmptyNote from '@/components/EmptyNote.vue'
import Field from '@/components/Field.vue'
import Meta from '@/components/Meta.vue'
import PageHeader from '@/components/PageHeader.vue'
import StatusPill from '@/components/StatusPill.vue'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const loading = ref(true)
const error = ref('')
const busy = ref(false)
const campaign = ref<Campaign | null>(null)
const creative = ref<Creative | null>(null)
const types = ref<NativeAssetType[]>([])
const assets = ref<NativeAsset[]>([])
const trackers = ref<NativeEventtracker[]>([])
const asset = reactive({
  asset_type_id: '',
  position: 0,
  required: false,
  text_value: '',
  number_value: '',
  image_url: '',
  image_width: 0,
  image_height: 0,
  mime_type: '',
  vast_url: '',
})
const tracker = reactive({ event: 1, method: 1, url: '' })

const campaignId = computed(() => String(route.params.campaignId))
const creativeId = computed(() => String(route.params.id))
const selected = computed(() => types.value.find((item) => item.id === asset.asset_type_id) ?? null)
const textKind = computed(() => !!selected.value && TEXT_KINDS.has(selected.value.kind))
const numberKind = computed(() => !!selected.value && NUMBER_KINDS.has(selected.value.kind))
const imageKind = computed(() => !!selected.value && IMAGE_KINDS.has(selected.value.kind))

function assetPreview(item: NativeAsset) {
  return item.text_value || item.number_value || item.image_url || item.vast_url || '—'
}

async function loadTypes() {
  if (!campaign.value) return
  const links = await demand.links.byCampaign(campaign.value.id)
  if (!links.length) {
    types.value = await demand.assetTypes.list()
    return
  }
  const batches = await Promise.all(links.map((link) => demand.assetTypes.list(link.auction_id)))
  const map = new Map<string, NativeAssetType>()
  for (const batch of batches) for (const item of batch) map.set(item.id, item)
  types.value = [...map.values()].sort((a, b) => a.code - b.code)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [foundCampaign, foundCreative] = await Promise.all([
      findCampaign(campaignId.value),
      findCreative(campaignId.value, creativeId.value),
    ])
    campaign.value = foundCampaign
    creative.value = foundCreative
    if (!campaign.value || !creative.value || campaign.value.format !== 'native') return
    const [typeRows, assetRows, trackerRows] = await Promise.all([
      loadTypes().then(() => types.value),
      demand.assets.list(creative.value.id),
      demand.trackers.list(creative.value.id),
    ])
    types.value = typeRows
    assets.value = assetRows
    trackers.value = trackerRows
  } catch {
    error.value = 'Не удалось загрузить креатив.'
    creative.value = null
  } finally {
    loading.value = false
  }
}

async function addAsset() {
  if (!creative.value || !selected.value) return
  busy.value = true
  try {
    const kind = selected.value.kind
    await demand.assets.create({
      creative_id: creative.value.id,
      asset_type_id: selected.value.id,
      kind,
      position: asset.position,
      required: asset.required,
      text_value: TEXT_KINDS.has(kind) ? asset.text_value : null,
      number_value: NUMBER_KINDS.has(kind) ? asset.number_value : null,
      image_url: IMAGE_KINDS.has(kind) ? asset.image_url : null,
      image_width: IMAGE_KINDS.has(kind) ? asset.image_width : null,
      image_height: IMAGE_KINDS.has(kind) ? asset.image_height : null,
      mime_type: IMAGE_KINDS.has(kind) && asset.mime_type.trim() ? asset.mime_type.trim() : null,
      vast_url: kind === 'video' ? asset.vast_url : null,
    })
    assets.value = await demand.assets.list(creative.value.id)
    toast.success('Ассет добавлен', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

async function removeAsset(id: string) {
  if (!creative.value || !window.confirm('Удалить ассет?')) return
  await demand.assets.remove(id)
  assets.value = assets.value.filter((item) => item.id !== id)
}

async function addTracker() {
  if (!creative.value) return
  busy.value = true
  try {
    await demand.trackers.create({
      creative_id: creative.value.id,
      event: tracker.event,
      method: tracker.method,
      url: tracker.url.trim(),
    })
    tracker.url = ''
    trackers.value = await demand.trackers.list(creative.value.id)
    toast.success('Трекер добавлен', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

async function removeTracker(id: string) {
  if (!creative.value || !window.confirm('Удалить трекер?')) return
  await demand.trackers.remove(id)
  trackers.value = trackers.value.filter((item) => item.id !== id)
}

async function remove() {
  if (!creative.value || !window.confirm('Удалить креатив?')) return
  await demand.creatives.remove(creative.value.id)
  router.push(`/campaigns/${campaignId.value}`)
}

onMounted(load)
</script>
