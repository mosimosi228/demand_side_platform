<template>
  <div class="space-y-4">
    <div class="flex items-center gap-3">
      <button type="button" class="btn btn-primary px-4 text-lg leading-none" @click="openPick = !openPick">+</button>
      <span class="text-sm text-white/50">Ассет</span>
    </div>
    <div v-if="openPick" class="grid max-h-52 gap-1 overflow-auto rounded-2xl border border-white/10 p-2">
      <button
        v-for="type in types"
        :key="type.id"
        type="button"
        class="rounded-xl px-3 py-2 text-left text-sm hover:bg-white/8"
        @click="add(type)"
      >
        {{ type.code }} · {{ type.name }}
      </button>
      <p v-if="!types.length" class="px-3 py-2 text-sm text-white/45">Типов ассетов нет</p>
    </div>

    <div v-if="ordered.length" class="space-y-3">
      <article
        v-for="(row, index) in ordered"
        :key="row.key"
        class="rounded-2xl border p-3"
        :class="dragOver === index ? 'border-pink-300' : 'border-white/8'"
        @dragover.prevent="onDragOver(index)"
        @drop.prevent="onDrop(index)"
      >
        <div class="mb-3 flex items-center justify-between gap-3">
          <div class="flex min-w-0 items-center gap-2">
            <button
              type="button"
              class="cursor-grab px-1 text-base leading-none text-white/40 active:cursor-grabbing"
              draggable="true"
              aria-label="Порядок"
              @dragstart="onDragStart(row.key, $event)"
              @dragend="finishDrag"
            >⋮⋮</button>
            <span class="truncate text-sm">{{ row.code }} · {{ row.name }}</span>
          </div>
          <button type="button" class="btn btn-danger py-1 text-xs" @click="drop(row)">Убрать</button>
        </div>
        <div class="grid items-end gap-3 sm:grid-cols-[minmax(0,1fr)_auto]">
          <Field v-if="textKind(row.kind)" label="Текст">
            <input v-model="row.text_value" class="input" />
          </Field>
          <Field v-else-if="numberKind(row.kind)" label="Число">
            <input v-model="row.number_value" class="input" />
          </Field>
          <MediaUpload
            v-else-if="imageKind(row.kind)"
            :ref="(el) => setMedia(row.key, el)"
            kind="image"
            :url="row.image_url"
            :mime="row.mime_type"
            :width="row.image_width || undefined"
            :height="row.image_height || undefined"
            @ready="onImageReady(row, $event)"
          />
          <Field v-else label="Файл">
            <button type="button" class="btn btn-ghost w-full" @click="pickFile(row.key)">
              {{ row.fileName || (row.vast_url ? 'Заменить файл' : 'Выбрать файл') }}
            </button>
            <input :id="`file-${row.key}`" class="hidden" type="file" accept="video/mp4,video/webm" @change="onFile(row, $event)" />
          </Field>
          <label class="mb-2 flex items-center gap-2 text-sm text-white/70">
            <input v-model="row.required" type="checkbox" class="accent-primary" />
            Обязательный
          </label>
        </div>
      </article>
    </div>
    <p v-else class="text-sm text-white/45">Ассетов пока нет</p>

    <Field label="Пиксели показа" hint="Срабатывают при показе native. URL по одному в строке.">
      <MacroField v-model="impressions" multiline placeholder="https://" />
    </Field>

    <div class="flex gap-3 overflow-x-auto pb-1">
      <article
        v-for="card in cards"
        :key="card.key"
        class="w-56 shrink-0 overflow-hidden bg-white text-[#1b1630] shadow-xl"
      >
        <div class="relative aspect-[1.91/1] bg-[#ece8f4]">
          <img v-if="card.src && !card.video" :src="card.src" alt="" class="h-full w-full object-cover" />
          <video v-else-if="card.src && card.video" :src="card.src" class="h-full w-full object-cover" muted playsinline />
          <span v-if="card.video" class="pointer-events-none absolute inset-0 grid place-items-center">
            <span class="text-on-accent grid h-12 w-12 place-items-center rounded-full bg-black/75 text-lg">▶</span>
          </span>
          <span v-if="hasIcon" class="absolute bottom-2 left-2 h-10 w-10 overflow-hidden rounded-lg bg-white shadow">
            <img v-if="iconShown" :src="iconShown" alt="" class="h-full w-full object-cover" />
          </span>
        </div>
        <div class="space-y-2 p-3">
          <div class="text-xs text-black/50">{{ sponsor || 'Спонсор' }}</div>
          <p class="text-sm font-semibold leading-5">{{ title || 'Заголовок' }}</p>
          <p v-if="description" class="text-sm leading-5 text-black/70">{{ description }}</p>
          <p v-if="extraLine" class="text-xs leading-4 text-black/45">{{ extraLine }}</p>
          <span v-if="cta" class="text-on-accent inline-flex rounded-full bg-primary px-3 py-1 text-xs font-medium">{{ cta }}</span>
        </div>
      </article>
    </div>
    <pre v-if="specPreview" class="max-h-64 overflow-auto whitespace-pre-wrap break-all rounded-2xl border border-white/8 bg-input p-3 font-mono text-[11px] text-white/70">{{ specPreview }}</pre>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import { resolveMedia } from '@/api/preview'
import type { AssetKind, NativeAsset, NativeAssetType } from '@/api/types'
import { IMAGE_KINDS, NUMBER_KINDS, TEXT_KINDS, splitList } from '@/catalog'
import Field from '@/components/Field.vue'
import MacroField from '@/components/MacroField.vue'
import MediaUpload from '@/components/MediaUpload.vue'

const props = defineProps<{ campaignId: string; creativeId: string; linkUrl?: string; clicktrackers?: string }>()
const toast = useToast()
const maxUploadBytes = 4 * 1024 * 1024
const maxVideoSeconds = 30

type Row = {
  key: string
  serverId: string
  asset_type_id: string
  kind: AssetKind
  code: number
  name: string
  position: number
  required: boolean
  text_value: string
  number_value: string
  image_url: string
  image_width: number
  image_height: number
  mime_type: string
  vast_url: string
  file: File | null
  preview: string
  fileName: string
}

const EXTRA = new Set<AssetKind>(['rating', 'likes', 'downloads', 'price', 'sale_price', 'phone', 'address', 'display_url', 'html'])

type MediaHandle = { file: () => Promise<File | null> }

const types = ref<NativeAssetType[]>([])
const medias = new Map<string, MediaHandle>()
const rows = ref<Row[]>([])
const removed = ref<string[]>([])
const openPick = ref(false)
const dragKey = ref('')
const dragOver = ref(-1)
const impressions = ref('')
const impIds = ref<{ id: string; url: string }[]>([])

const ordered = computed(() => [...rows.value].sort((a, b) => a.position - b.position || a.name.localeCompare(b.name)))

function textKind(kind: AssetKind) {
  return TEXT_KINDS.has(kind)
}
function numberKind(kind: AssetKind) {
  return NUMBER_KINDS.has(kind)
}
function imageKind(kind: AssetKind) {
  return IMAGE_KINDS.has(kind)
}
function shown(row: Row) {
  return row.preview || resolveMedia(row.image_url)
}
function videoShown(row: Row) {
  return row.preview || resolveMedia(row.vast_url)
}
function filled(row: Row) {
  if (textKind(row.kind)) return Boolean(row.text_value.trim())
  if (numberKind(row.kind)) return Boolean(row.number_value.trim())
  if (imageKind(row.kind)) return Boolean((row.image_url || row.file) && row.image_width >= 1 && row.image_height >= 1)
  return Boolean(row.file || row.vast_url.trim())
}
function firstText(kind: AssetKind, code?: number) {
  return ordered.value.find((row) => row.kind === kind && (code == null || row.code === code) && row.text_value.trim())
}

const title = computed(() => firstText('title')?.text_value.trim() || '')
const description = computed(() => firstText('text', 2)?.text_value.trim() || '')
const sponsor = computed(() => firstText('sponsored')?.text_value.trim() || '')
const cta = computed(() => firstText('cta')?.text_value.trim() || '')
const iconRow = computed(() => ordered.value.find((item) => item.kind === 'icon'))
const hasIcon = computed(() => Boolean(iconRow.value))
const iconShown = computed(() => (iconRow.value ? shown(iconRow.value) : ''))
const extraLine = computed(() =>
  ordered.value
    .filter((row) => EXTRA.has(row.kind) || (row.kind === 'text' && row.code !== 2))
    .map((row) => row.text_value.trim() || row.number_value.trim())
    .filter(Boolean)
    .join(' · '),
)

const cards = computed(() => {
  const images = ordered.value.filter((row) => row.kind === 'image')
  const videos = ordered.value.filter((row) => row.kind === 'video')
  const visual = [
    ...images.map((row) => ({ key: row.key, src: shown(row), video: false, position: row.position })),
    ...videos.map((row) => ({ key: row.key, src: videoShown(row), video: true, position: row.position })),
  ].sort((a, b) => a.position - b.position)
  if (!images.length) visual.unshift({ key: 'empty-image', src: '', video: false, position: -1 })
  return visual
})

function assetNode(row: Row, id: number) {
  const base = { id, required: row.required ? 1 : 0 }
  if (row.kind === 'title') return { ...base, title: { text: row.text_value.trim() } }
  if (imageKind(row.kind)) return { ...base, img: { type: row.code, url: shown(row), w: row.image_width, h: row.image_height } }
  if (row.kind === 'video') return { ...base, video: { vasttag: videoShown(row) } }
  return { ...base, data: { type: row.code, value: row.text_value.trim() || row.number_value.trim() } }
}

const specPreview = computed(() => {
  const ready = ordered.value.filter((row) => filled(row) && (!imageKind(row.kind) || shown(row)))
  const assets = ready.map((row, index) => assetNode(row, index + 1))
  if (!assets.length && !(props.linkUrl || '').trim()) return ''
  const body: Record<string, unknown> = { ver: '1.2', assets }
  const click = (props.linkUrl || '').trim()
  if (click) body.link = { url: click, clicktrackers: splitList(props.clicktrackers || '') }
  const trackers = splitList(impressions.value).map((url) => ({ event: 1, method: 1, url }))
  if (trackers.length) body.eventtrackers = trackers
  return JSON.stringify({ native: body }, null, 2)
})

function onDragStart(key: string, event: DragEvent) {
  dragKey.value = key
  event.dataTransfer?.setData('text/plain', key)
  if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move'
}

function onDragOver(index: number) {
  dragOver.value = index
}

function finishDrag() {
  dragKey.value = ''
  dragOver.value = -1
}

function onDrop(index: number) {
  const from = ordered.value.findIndex((row) => row.key === dragKey.value)
  if (from < 0 || from === index) {
    finishDrag()
    return
  }
  const next = ordered.value.filter((row) => row.key !== dragKey.value)
  const target = ordered.value[index]
  let to = next.findIndex((row) => row.key === target.key)
  if (to < 0) to = next.length
  if (from < index) to += 1
  next.splice(Math.min(to, next.length), 0, ordered.value[from])
  next.forEach((row, place) => {
    row.position = place
  })
  rows.value = next
  finishDrag()
}

function add(type: NativeAssetType) {
  const position = rows.value.reduce((max, row) => Math.max(max, row.position), -1) + 1
  rows.value.push({
    key: crypto.randomUUID(),
    serverId: '',
    asset_type_id: type.id,
    kind: type.kind,
    code: type.code,
    name: type.name,
    position,
    required: type.kind === 'title' || type.kind === 'image',
    text_value: '',
    number_value: '',
    image_url: '',
    image_width: 0,
    image_height: 0,
    mime_type: '',
    vast_url: '',
    file: null,
    preview: '',
    fileName: '',
  })
  openPick.value = false
}

function drop(row: Row) {
  if (row.serverId) removed.value.push(row.serverId)
  if (row.preview) URL.revokeObjectURL(row.preview)
  rows.value = rows.value.filter((item) => item.key !== row.key)
}

function setMedia(key: string, el: unknown) {
  if (el && typeof el === 'object' && 'file' in el) medias.set(key, el as MediaHandle)
  else medias.delete(key)
}

function pickFile(key: string) {
  document.getElementById(`file-${key}`)?.click()
}

async function onImageReady(row: Row, meta: { mime: string; width: number; height: number }) {
  const file = await medias.get(row.key)?.file()
  if (!file) return
  if (row.preview) URL.revokeObjectURL(row.preview)
  row.file = file
  row.fileName = file.name
  row.mime_type = file.type || meta.mime
  row.preview = URL.createObjectURL(file)
  row.image_width = meta.width
  row.image_height = meta.height
}

function loadImage(src: string) {
  return new Promise<HTMLImageElement>((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('image'))
    img.src = src
  })
}

async function onFile(row: Row, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  if (file.size > maxUploadBytes) {
    toast.error('Файл больше 4 МБ', { position: 'top-right' })
    input.value = ''
    return
  }
  const preview = URL.createObjectURL(file)
  if (row.kind === 'video') {
    const video = document.createElement('video')
    video.preload = 'metadata'
    video.onloadedmetadata = () => {
      const seconds = Math.round(video.duration) || 0
      if (seconds <= 0 || seconds > maxVideoSeconds) {
        toast.error('Ролик должен быть не длиннее 30 секунд', { position: 'top-right' })
        URL.revokeObjectURL(preview)
        input.value = ''
        return
      }
      if (row.preview) URL.revokeObjectURL(row.preview)
      row.file = file
      row.mime_type = file.type
      row.preview = preview
      row.fileName = file.name
    }
    video.onerror = () => {
      toast.error('Не удалось прочитать ролик', { position: 'top-right' })
      URL.revokeObjectURL(preview)
      input.value = ''
    }
    video.src = preview
    return
  }
  if (row.preview) URL.revokeObjectURL(row.preview)
  row.file = file
  row.fileName = file.name
  row.mime_type = file.type
  row.preview = preview
  const img = await loadImage(preview)
  row.image_width = img.naturalWidth
  row.image_height = img.naturalHeight
}

async function loadTypes() {
  const links = await demand.links.byCampaign(props.campaignId)
  if (!links.length) {
    types.value = await demand.assetTypes.list()
    return
  }
  const batches = await Promise.all(links.map((link) => demand.assetTypes.list(link.auction_id)))
  const map = new Map<string, NativeAssetType>()
  for (const batch of batches) for (const item of batch) map.set(item.id, item)
  types.value = [...map.values()].sort((a, b) => a.code - b.code || a.name.localeCompare(b.name))
}

function fromSaved(row: NativeAsset): Row {
  const type = types.value.find((item) => item.id === row.asset_type_id)
  return {
    key: row.id,
    serverId: row.id,
    asset_type_id: row.asset_type_id,
    kind: row.kind,
    code: type?.code ?? 0,
    name: type?.name || row.kind,
    position: row.position,
    required: row.required,
    text_value: row.text_value || '',
    number_value: row.number_value == null ? '' : String(row.number_value),
    image_url: row.image_url || '',
    image_width: row.image_width || 0,
    image_height: row.image_height || 0,
    mime_type: row.mime_type || '',
    vast_url: row.vast_url || '',
    file: null,
    preview: '',
    fileName: '',
  }
}

async function loadSaved(id: string) {
  const [assets, trackers] = await Promise.all([demand.assets.list(id), demand.trackers.list(id)])
  for (const row of rows.value) if (row.preview) URL.revokeObjectURL(row.preview)
  rows.value = assets.map(fromSaved)
  removed.value = []
  const shownTrackers = trackers.filter((item) => item.event === 1)
  impIds.value = shownTrackers.map((item) => ({ id: item.id, url: item.url }))
  impressions.value = shownTrackers.map((item) => item.url).join('\n')
}

function bodyOf(row: Row) {
  const text = textKind(row.kind)
  const number = numberKind(row.kind)
  const image = imageKind(row.kind)
  return {
    creative_id: props.creativeId,
    asset_type_id: row.asset_type_id,
    kind: row.kind,
    position: Number.isFinite(row.position) ? Math.max(0, row.position) : 0,
    required: row.required,
    text_value: text ? row.text_value.trim() : null,
    number_value: number ? row.number_value.trim() : null,
    image_url: image ? row.image_url : null,
    image_width: image ? row.image_width : null,
    image_height: image ? row.image_height : null,
    mime_type: image && row.mime_type ? row.mime_type : null,
    vast_url: row.kind === 'video' ? row.vast_url.trim() : null,
  }
}

async function save(creativeId: string) {
  for (const id of removed.value) await demand.assets.remove(id)
  removed.value = []
  for (const row of rows.value) {
    if (!filled(row)) {
      if (row.serverId) {
        await demand.assets.remove(row.serverId)
        row.serverId = ''
      }
      continue
    }
    if (row.file) {
      const stored = await demand.uploads.create(row.file)
      row.mime_type = row.file.type || stored.mime
      if (row.kind === 'video') row.vast_url = stored.url
      else row.image_url = stored.url
      row.file = null
      if (row.preview) URL.revokeObjectURL(row.preview)
      row.preview = ''
    }
    const body = { ...bodyOf(row), creative_id: creativeId }
    if (row.serverId) await demand.assets.update(row.serverId, body)
    else {
      const created = await demand.assets.create(body)
      row.serverId = created.id
    }
  }
  const next = [...new Set(splitList(impressions.value))]
  const want = new Set(next)
  for (const url of next) {
    if (impIds.value.some((item) => item.url === url)) continue
    const tracker = await demand.trackers.create({ creative_id: creativeId, event: 1, method: 1, url })
    impIds.value.push({ id: tracker.id, url: tracker.url })
  }
  for (const item of [...impIds.value]) {
    if (want.has(item.url)) continue
    await demand.trackers.remove(item.id)
    impIds.value = impIds.value.filter((row) => row.id !== item.id)
  }
}

onMounted(async () => {
  await loadTypes()
  if (props.creativeId) await loadSaved(props.creativeId)
})

onBeforeUnmount(() => {
  for (const row of rows.value) if (row.preview) URL.revokeObjectURL(row.preview)
})

defineExpose({ save })
</script>
