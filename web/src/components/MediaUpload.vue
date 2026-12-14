<template>
  <div class="space-y-3">
    <button type="button" class="btn btn-primary" @click="open = true">
      {{ fileName || url ? 'Изменить файл' : kind === 'image' ? 'Загрузить картинку' : 'Загрузить ролик' }}
    </button>
    <div v-if="kind === 'image' && localPreview && cropReady && !open" class="overflow-hidden rounded-xl" :style="thumbFrame">
      <img :src="localPreview" alt="" draggable="false" class="block max-w-none" :style="thumbImage" />
    </div>
    <img v-else-if="kind === 'image' && shownURL && !open" :src="shownURL" alt="" class="max-h-40 rounded-xl" />
    <video
      v-else-if="kind === 'video' && (localPreview || url) && !open"
      :src="localPreview || resolvedURL"
      class="max-h-64 w-full rounded-xl bg-black"
      controls
      playsinline
      preload="metadata"
    />
    <p v-if="fileName || url" class="text-xs text-white/45">{{ mime || 'файл' }} · {{ current.w }}×{{ current.h }}<template v-if="duration"> · {{ duration }} с</template></p>

    <Teleport to="body">
      <div v-if="open" class="dt-modal" @click.self="open = false">
      <div class="card w-full max-w-3xl space-y-4">
        <h3 class="font-display text-xl">{{ kind === 'image' ? 'Загрузка картинки' : 'Загрузка ролика' }}</h3>
        <input ref="input" class="hidden" type="file" :accept="accept" @change="onFile" />
        <button
          type="button"
          class="w-full rounded-2xl border border-dashed border-white/15 bg-input px-4 py-8 text-center transition hover:border-pink-300/50"
          @click="input?.click()"
        >
          <span class="block text-sm">{{ fileName || (kind === 'image' ? 'Выбрать картинку' : 'Выбрать ролик') }}</span>
          <span class="mt-1 block text-xs text-white/40">{{ kind === 'image' ? 'JPEG, PNG, GIF, WebP · до 4 МБ · пропорция IAB' : 'MP4 или WebM · до 4 МБ · не длиннее 30 с' }}</span>
        </button>

        <div v-if="kind === 'image' && localPreview" class="relative inline-block max-w-full select-none">
          <img ref="imageEl" :src="localPreview" alt="" class="block max-h-[50vh] max-w-full rounded-xl" draggable="false" @load="onImageLoad" />
          <template v-if="cropReady">
            <div class="pointer-events-none absolute bg-black/50" :style="maskTop"></div>
            <div class="pointer-events-none absolute bg-black/50" :style="maskLeft"></div>
            <div class="pointer-events-none absolute bg-black/50" :style="maskRight"></div>
            <div class="pointer-events-none absolute bg-black/50" :style="maskBottom"></div>
            <div class="absolute cursor-move border-2 border-pink-400" :style="cropStyle" @mousedown.prevent="startDrag" @wheel.prevent="onWheel"></div>
          </template>
        </div>
        <video v-if="kind === 'video' && localPreview" :src="localPreview" class="max-h-64 w-full rounded-xl bg-black" controls preload="metadata" @loadedmetadata="onVideo" />

        <Field label="Размер" :hint="kind === 'image' ? 'Рамка крутится колёсиком. Картинка сохранится в размере IAB.' : 'Размер ролика приводится к стандарту IAB.'">
          <SelectField
            :model-value="sizeKey"
            :options="sizeOptions"
            :allow-empty="false"
            @update:model-value="(value) => onSize(String(value))"
          />
        </Field>
        <p v-if="error" class="text-sm text-red-300">{{ error }}</p>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-ghost" @click="open = false">Закрыть</button>
          <button type="button" class="btn btn-primary" @click="finish">Готово</button>
        </div>
      </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { previewURL, resolveMedia } from '@/api/preview'
import { IAB_BANNER_SIZES, IAB_VIDEO_SIZES, adSizeKey, findAdSize, nearestAdSize, type AdSize } from '@/catalog'
import Field from '@/components/Field.vue'
import SelectField from '@/components/SelectField.vue'

const props = defineProps<{
  kind: 'image' | 'video'
  url?: string
  mime?: string
  width?: number
  height?: number
  duration?: number | null
}>()
const emit = defineEmits<{
  meta: [value: { mime: string; width: number; height: number; duration: number | null }]
  ready: [value: { mime: string; width: number; height: number; duration: number | null }]
}>()

const open = ref(false)
watch(open, (value) => {
  document.body.style.overflow = value ? 'hidden' : ''
  if (value) nextTick(holdModal)
})
onBeforeUnmount(() => {
  document.body.style.overflow = ''
})
const input = ref<HTMLInputElement | null>(null)
const imageEl = ref<HTMLImageElement | null>(null)
const maxUploadBytes = 4 * 1024 * 1024
const maxVideoSeconds = 30
const fileName = ref('')
const error = ref('')
const localFile = ref<File | null>(null)
const localPreview = ref('')
const remotePreview = ref('')
const resolvedURL = computed(() => resolveMedia(props.url || ''))
const shownURL = computed(() => remotePreview.value || resolvedURL.value)
const source = ref<HTMLImageElement | null>(null)
const mime = ref(props.url ? props.mime || '' : '')
const duration = ref<number | null>(props.duration ?? null)
const sizes = computed(() => (props.kind === 'image' ? IAB_BANNER_SIZES : IAB_VIDEO_SIZES))
const sizeOptions = computed(() =>
  sizes.value.map((item) => ({ value: adSizeKey(item), title: `${item.w}×${item.h} · ${item.name}` })),
)
const current = ref<AdSize>(initialSize())
const sizeKey = computed(() => adSizeKey(current.value))
const accept = computed(() => (props.kind === 'image' ? 'image/jpeg,image/png,image/gif,image/webp' : 'video/mp4,video/webm'))

const cropZoom = ref(1)
const cropReady = ref(false)
const viewW = ref(0)
const viewH = ref(0)
const cropX = ref(0)
const cropY = ref(0)
const cropW = ref(0)
const cropH = ref(0)
let dragX = 0
let dragY = 0
let originX = 0
let originY = 0

const cropStyle = computed(() => ({ left: `${cropX.value}px`, top: `${cropY.value}px`, width: `${cropW.value}px`, height: `${cropH.value}px` }))
const maskTop = computed(() => ({ left: '0px', top: '0px', width: `${viewW.value}px`, height: `${cropY.value}px` }))
const maskLeft = computed(() => ({ left: '0px', top: `${cropY.value}px`, width: `${cropX.value}px`, height: `${cropH.value}px` }))
const maskRight = computed(() => ({
  left: `${cropX.value + cropW.value}px`,
  top: `${cropY.value}px`,
  width: `${Math.max(0, viewW.value - cropX.value - cropW.value)}px`,
  height: `${cropH.value}px`,
}))
const maskBottom = computed(() => ({
  left: '0px',
  top: `${cropY.value + cropH.value}px`,
  width: `${viewW.value}px`,
  height: `${Math.max(0, viewH.value - cropY.value - cropH.value)}px`,
}))

function clipStyle(max: number) {
  const scale = !cropW.value || !cropH.value ? 1 : Math.min(max / cropW.value, max / cropH.value, 1)
  return {
    frame: { width: `${cropW.value * scale}px`, height: `${cropH.value * scale}px` },
    image: {
      width: `${viewW.value * scale}px`,
      height: `${viewH.value * scale}px`,
      marginLeft: `${-cropX.value * scale}px`,
      marginTop: `${-cropY.value * scale}px`,
    },
  }
}

const thumbClip = computed(() => clipStyle(160))
const thumbFrame = computed(() => thumbClip.value.frame)
const thumbImage = computed(() => thumbClip.value.image)

function initialSize() {
  const list = props.kind === 'image' ? IAB_BANNER_SIZES : IAB_VIDEO_SIZES
  if (props.width && props.height) return nearestAdSize(props.width, props.height, list)
  return list[0]
}

function publish() {
  emit('meta', { mime: mime.value, width: current.value.w, height: current.value.h, duration: duration.value })
}

function onSize(key: string) {
  current.value = findAdSize(key, sizes.value)
  cropZoom.value = 1
  layoutCrop()
}

function finish() {
  if (error.value) return
  if (props.kind === 'video' && localFile.value && (duration.value == null || duration.value <= 0 || duration.value > maxVideoSeconds)) {
    error.value = 'Ролик должен быть не длиннее 30 секунд'
    return
  }
  const value = { mime: mime.value, width: current.value.w, height: current.value.h, duration: duration.value }
  emit('meta', value)
  open.value = false
  emit('ready', value)
}

async function onFile(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  error.value = ''
  if (file.size > maxUploadBytes) {
    error.value = 'Файл больше 4 МБ'
    localFile.value = null
    return
  }
  if (localPreview.value) URL.revokeObjectURL(localPreview.value)
  localFile.value = file
  fileName.value = file.name
  mime.value = file.type
  const previewUrl = URL.createObjectURL(file)
  cropReady.value = false
  if (props.kind === 'image') {
    const img = await loadImage(previewUrl)
    source.value = img
    current.value = nearestAdSize(img.naturalWidth, img.naturalHeight, sizes.value)
    localPreview.value = previewUrl
    publish()
    await nextTick()
    layoutCrop()
    holdModal()
    return
  }
  localPreview.value = previewUrl
}

function onVideo(event: Event) {
  const video = event.target as HTMLVideoElement
  if (!video.videoWidth || !localFile.value) return
  current.value = nearestAdSize(video.videoWidth, video.videoHeight, sizes.value)
  duration.value = Math.round(video.duration) || null
  mime.value = localFile.value.type || mime.value
  if (duration.value == null || duration.value <= 0 || duration.value > maxVideoSeconds) {
    error.value = 'Ролик должен быть не длиннее 30 секунд'
    localFile.value = null
    return
  }
  publish()
}

function onImageLoad() {
  layoutCrop()
  holdModal()
}

function holdModal() {
  const modal = document.querySelector('.dt-modal')
  if (!(modal instanceof HTMLElement)) return
  modal.scrollTop = Math.max(0, (modal.scrollHeight - modal.clientHeight) / 2)
}

function layoutCrop() {
  if (props.kind !== 'image') return
  const el = imageEl.value
  if (!el?.clientWidth || !el.clientHeight) return
  viewW.value = el.clientWidth
  viewH.value = el.clientHeight
  const ratio = current.value.w / current.value.h
  let boxW = viewW.value
  let boxH = boxW / ratio
  if (boxH > viewH.value) {
    boxH = viewH.value
    boxW = boxH * ratio
  }
  const zoom = Math.max(1, cropZoom.value)
  cropW.value = boxW / zoom
  cropH.value = boxH / zoom
  cropX.value = (viewW.value - cropW.value) / 2
  cropY.value = (viewH.value - cropH.value) / 2
  cropReady.value = true
}

function onWheel(event: WheelEvent) {
  if (!cropReady.value) return
  const next = Math.max(1, Math.min(4, cropZoom.value + (event.deltaY < 0 ? 0.12 : -0.12)))
  if (next === cropZoom.value) return
  const centerX = cropX.value + cropW.value / 2
  const centerY = cropY.value + cropH.value / 2
  cropZoom.value = next
  const ratio = current.value.w / current.value.h
  let baseW = viewW.value
  let baseH = baseW / ratio
  if (baseH > viewH.value) {
    baseH = viewH.value
    baseW = baseH * ratio
  }
  const nextW = Math.max(24, baseW / next)
  const nextH = Math.max(24, baseH / next)
  cropW.value = nextW
  cropH.value = nextH
  cropX.value = Math.max(0, Math.min(viewW.value - nextW, centerX - nextW / 2))
  cropY.value = Math.max(0, Math.min(viewH.value - nextH, centerY - nextH / 2))
}

function startDrag(event: MouseEvent) {
  dragX = event.clientX
  dragY = event.clientY
  originX = cropX.value
  originY = cropY.value
  window.addEventListener('mousemove', moveDrag)
  window.addEventListener('mouseup', stopDrag)
}

function moveDrag(event: MouseEvent) {
  const maxX = Math.max(0, viewW.value - cropW.value)
  const maxY = Math.max(0, viewH.value - cropH.value)
  cropX.value = Math.max(0, Math.min(maxX, originX + event.clientX - dragX))
  cropY.value = Math.max(0, Math.min(maxY, originY + event.clientY - dragY))
}

function stopDrag() {
  window.removeEventListener('mousemove', moveDrag)
  window.removeEventListener('mouseup', stopDrag)
}

function loadImage(src: string) {
  return new Promise<HTMLImageElement>((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('image'))
    img.src = src
  })
}

function outputType() {
  return localFile.value?.type === 'image/gif' ? 'image/png' : localFile.value?.type || 'image/png'
}

async function file(): Promise<File | null> {
  if (!localFile.value) return null
  if (props.kind === 'video') return localFile.value
  const img = source.value
  if (!img || !cropReady.value || !viewW.value || !viewH.value) return localFile.value
  const scaleX = img.naturalWidth / viewW.value
  const scaleY = img.naturalHeight / viewH.value
  const canvas = document.createElement('canvas')
  canvas.width = current.value.w
  canvas.height = current.value.h
  const ctx = canvas.getContext('2d')
  if (!ctx) return localFile.value
  ctx.drawImage(
    img,
    cropX.value * scaleX,
    cropY.value * scaleY,
    cropW.value * scaleX,
    cropH.value * scaleY,
    0,
    0,
    canvas.width,
    canvas.height,
  )
  const type = outputType()
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, type, 0.92))
  if (!blob) return localFile.value
  const ext = type === 'image/jpeg' ? 'jpg' : type.split('/')[1] || 'png'
  return new File([blob], `banner.${ext}`, { type })
}

watch(
  () => [props.width, props.height, props.mime, props.duration],
  () => {
    if (localFile.value) return
    mime.value = props.mime || ''
    duration.value = props.duration ?? null
    if (props.width && props.height) current.value = nearestAdSize(props.width, props.height, sizes.value)
    publish()
  },
)

watch(
  () => props.url,
  async (url) => {
    remotePreview.value = ''
    if (!url || props.kind !== 'image') return
    remotePreview.value = await previewURL(url)
  },
  { immediate: true },
)

onMounted(publish)

onBeforeUnmount(() => {
  stopDrag()
  if (localPreview.value) URL.revokeObjectURL(localPreview.value)
})

defineExpose({ file })
</script>
