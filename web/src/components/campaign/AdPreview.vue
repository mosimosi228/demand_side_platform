<template>
  <div class="space-y-3">
    <!-- DISPLAY (Banner / Iframe) -->
    <template v-if="format === 'display'">
      <div class="flex flex-wrap items-center gap-3 text-xs text-white/55">
        <span>Размер: {{ displayWidth }}×{{ displayHeight }}</span>
        <span v-if="bid.adomain?.length">adomain: {{ bid.adomain.join(', ') }}</span>
      </div>
      <div class="rounded-2xl border border-white/10 bg-input p-4">
        <a
          v-if="displayImage"
          :href="displayHref || undefined"
          target="_blank"
          rel="noopener noreferrer"
          class="mx-auto block"
          :style="{ width: '100%', maxWidth: `${displayWidth}px` }"
        >
          <img :src="displayImage" alt="" class="block h-auto w-full" />
        </a>
        <div
          v-else-if="displayFrame"
          class="relative mx-auto w-full overflow-hidden [container-type:inline-size]"
          :style="{ maxWidth: `${displayWidth}px`, aspectRatio: `${displayWidth} / ${displayHeight}` }"
        >
          <iframe
            :src="displayFrame"
            class="absolute left-0 top-0 border-0 bg-white"
            sandbox="allow-scripts"
            scrolling="no"
            title="Display preview"
            :style="{
              width: `${displayWidth}px`,
              height: `${displayHeight}px`,
              transformOrigin: 'top left',
              transform: `scale(min(1, calc(100cqw / ${displayWidth}px)))`,
            }"
          />
        </div>
        <p v-else class="text-sm text-white/50">В ставке нет картинки.</p>
      </div>
    </template>

    <!-- VIDEO (VAST 3.0 XML) -->
    <template v-else-if="format === 'video'">
      <div class="flex flex-wrap items-center gap-3 text-xs text-white/55">
        <span v-if="vast.duration">Длительность: {{ vast.duration }}</span>
        <span v-if="vast.skipOffset">Пропуск через: {{ vast.skipOffset }}</span>
        <span v-if="vast.mime">MIME: {{ vast.mime }}</span>
        <span v-if="vast.width && vast.height">{{ vast.width }}×{{ vast.height }}</span>
      </div>
      <div class="overflow-hidden rounded-2xl border border-white/10 bg-black">
        <video
          v-if="vast.mediaUrl"
          :src="vast.playUrl"
          controls
          playsinline
          class="mx-auto max-h-[360px] w-full bg-black"
        />
        <div v-else-if="vast.wrapperUrl" class="space-y-2 p-4 text-sm text-white/75">
          <p class="font-medium text-white">VAST Wrapper</p>
          <p class="break-all font-mono text-xs text-pink-200">{{ vast.wrapperUrl }}</p>
        </div>
        <div v-else class="p-4 text-sm text-white/50">Не удалось извлечь MediaFile из VAST XML.</div>
      </div>
      <div v-if="vast.clickThrough || vast.impressions.length" class="flex flex-wrap items-center justify-between gap-3 text-xs">
        <a
          v-if="vast.clickThrough"
          :href="vast.clickThrough"
          target="_blank"
          rel="noopener noreferrer"
          class="btn btn-primary py-1.5 text-xs"
        >
          Перейти по ClickThrough
        </a>
        <span v-if="vast.impressions.length" class="text-white/50">Пикселей показа: {{ vast.impressions.length }}</span>
      </div>
    </template>

    <!-- NATIVE (OpenRTB Native 1.2 JSON) -->
    <template v-else-if="format === 'native'">
      <div v-if="nativeCard" class="space-y-3">
        <a
          :href="nativeCard.linkUrl || '#'"
          target="_blank"
          rel="noopener noreferrer"
          class="block w-full max-w-sm overflow-hidden bg-white text-[#1b1630] shadow-xl transition hover:opacity-95"
        >
          <div class="relative aspect-[1.91/1] bg-[#ece8f4]">
            <img v-if="nativeImages.image" :src="nativeImages.image" alt="" class="h-full w-full object-cover" />
            <video v-else-if="nativeCard.videoUrl" :src="resolveMedia(nativeCard.videoUrl)" controls playsinline class="h-full w-full object-cover" />
            <span v-if="nativeCard.iconUrl" class="absolute bottom-2 left-2 h-10 w-10 overflow-hidden rounded-lg bg-white shadow">
              <img v-if="nativeImages.icon" :src="nativeImages.icon" alt="" class="h-full w-full object-cover" />
            </span>
          </div>
          <div class="space-y-2 p-3">
            <div v-if="nativeCard.sponsor" class="text-xs text-black/50">{{ nativeCard.sponsor }}</div>
            <p class="text-sm font-semibold leading-5">{{ nativeCard.title || 'Без заголовка' }}</p>
            <p v-if="nativeCard.description" class="text-sm leading-5 text-black/70">{{ nativeCard.description }}</p>
            <p v-if="nativeCard.extra" class="text-xs leading-4 text-black/45">{{ nativeCard.extra }}</p>
            <span v-if="nativeCard.cta" class="text-on-accent inline-flex rounded-full bg-primary px-3 py-1 text-xs font-medium">
              {{ nativeCard.cta }}
            </span>
          </div>
        </a>
        <div class="flex flex-wrap gap-4 text-xs text-white/50">
          <span v-if="nativeCard.linkUrl" class="break-all">Ссылка: {{ nativeCard.linkUrl }}</span>
          <span>Clicktrackers: {{ nativeCard.clickTrackers.length }}</span>
          <span>Eventtrackers: {{ nativeCard.eventTrackers.length }}</span>
        </div>
      </div>
      <p v-else class="text-sm text-red-300">Не удалось разобрать Native JSON из bid.adm.</p>
    </template>

    <!-- URL (Pops / Redirect) -->
    <template v-else>
      <div class="space-y-3 rounded-2xl border border-white/10 bg-input p-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="rounded-full bg-pink-500/20 px-2.5 py-1 text-xs font-medium text-pink-200">
            {{ urlTabLabel }}
          </span>
          <span v-if="bid.adomain?.length" class="text-xs text-white/45">{{ bid.adomain.join(', ') }}</span>
        </div>
        <div>
          <p class="text-xs text-white/45">Целевой URL (bid.adm)</p>
          <p class="mt-1 break-all font-mono text-sm text-white">{{ bid.adm || '—' }}</p>
        </div>
        <div v-if="bid.adm">
          <a
            :href="bid.adm"
            target="_blank"
            rel="noopener noreferrer"
            class="btn btn-primary py-1.5 text-xs"
          >
            Открыть URL в новой вкладке
          </a>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { absoluteMedia, previewURL, resolveMedia } from '@/api/preview'
import type { Format, OpenRTBBid } from '@/api/types'
import { TAB_LABEL } from '@/catalog'

const props = defineProps<{ format: Format; bid: OpenRTBBid }>()

const displayWidth = computed(() => Math.max(1, Number(props.bid.w) || 300))
const displayHeight = computed(() => Math.max(1, Number(props.bid.h) || 250))
const displayImage = ref('')
const displayFrame = ref('')
const displayHref = ref('')

function displayParts(adm: string) {
  const empty = { image: '', frame: '', href: '' }
  if (!adm) return empty
  const doc = new DOMParser().parseFromString(adm, 'text/html')
  let image = ''
  for (const img of doc.querySelectorAll('img')) {
    const w = Number(img.getAttribute('width') || 0)
    const h = Number(img.getAttribute('height') || 0)
    if (w === 1 && h === 1) continue
    const src = img.getAttribute('src') || ''
    if (src) {
      image = src
      break
    }
  }
  const link = doc.querySelector('a')
  return {
    image,
    frame: image ? '' : doc.querySelector('iframe')?.getAttribute('src') || '',
    href: link?.getAttribute('href') || '',
  }
}

watch(
  () => [props.format, props.bid.adm] as const,
  async ([format, adm]) => {
    displayImage.value = ''
    displayFrame.value = ''
    displayHref.value = ''
    if (format !== 'display') return
    const parts = displayParts(adm || '')
    displayHref.value = parts.href
    if (parts.image) {
      const own = absoluteMedia(parts.image)
      displayImage.value = own.startsWith(location.origin + '/media/') ? own : await previewURL(parts.image)
      return
    }
    displayFrame.value = parts.frame ? absoluteMedia(parts.frame) : ''
  },
  { immediate: true },
)
const nativeImages = ref({ image: '', icon: '' })

const vast = computed(() => {
  const empty = { mediaUrl: '', playUrl: '', wrapperUrl: '', mime: '', duration: '', skipOffset: '', clickThrough: '', width: '', height: '', impressions: [] as string[] }
  if (props.format !== 'video' || !props.bid.adm) return empty
  try {
    const parser = new DOMParser()
    const doc = parser.parseFromString(props.bid.adm, 'text/xml')
    const media = doc.querySelector('MediaFile')
    const wrapper = doc.querySelector('VASTAdTagURI')
    const linear = doc.querySelector('Linear')
    const duration = doc.querySelector('Duration')?.textContent?.trim() || ''
    const clickThrough = doc.querySelector('ClickThrough')?.textContent?.trim() || ''
    const impressions = Array.from(doc.querySelectorAll('Impression'))
      .map((el) => el.textContent?.trim() || '')
      .filter(Boolean)
    const mediaUrl = media?.textContent?.trim() || ''
    return {
      mediaUrl,
      playUrl: absoluteMedia(mediaUrl),
      wrapperUrl: wrapper?.textContent?.trim() || '',
      mime: media?.getAttribute('type') || '',
      width: media?.getAttribute('width') || '',
      height: media?.getAttribute('height') || '',
      duration,
      skipOffset: linear?.getAttribute('skipoffset') || '',
      clickThrough,
      impressions,
    }
  } catch {
    return empty
  }
})

const nativeCard = computed(() => {
  if (props.format !== 'native' || !props.bid.adm) return null
  try {
    const parsed = JSON.parse(props.bid.adm) as { native?: Record<string, unknown> } & Record<string, unknown>
    const root = (parsed.native || parsed) as {
      assets?: Array<{
        id?: number
        title?: { text?: string }
        img?: { type?: number; url?: string }
        video?: { vasttag?: string }
        data?: { type?: number; value?: string }
      }>
      link?: { url?: string; clicktrackers?: string[] }
      eventtrackers?: Array<{ event?: number; method?: number; url?: string }>
    }
    const assets = root.assets || []
    let title = ''
    let description = ''
    let sponsor = ''
    let cta = ''
    let imageUrl = ''
    let iconUrl = ''
    let videoUrl = ''
    const extras: string[] = []

    for (const asset of assets) {
      if (asset.title?.text && !title) title = asset.title.text
      else if (asset.img?.url) {
        if (asset.img.type === 1 && !iconUrl) iconUrl = asset.img.url
        else if (!imageUrl) imageUrl = asset.img.url
      } else if (asset.video?.vasttag && !videoUrl) {
        videoUrl = asset.video.vasttag
      } else if (asset.data?.value) {
        if (asset.data.type === 1 && !sponsor) sponsor = asset.data.value
        else if (asset.data.type === 2 && !description) description = asset.data.value
        else if (asset.data.type === 12 && !cta) cta = asset.data.value
        else extras.push(asset.data.value)
      }
    }
    return {
      title,
      description,
      sponsor,
      cta,
      imageUrl,
      iconUrl,
      videoUrl,
      extra: extras.join(' · '),
      linkUrl: root.link?.url || '',
      clickTrackers: root.link?.clicktrackers || [],
      eventTrackers: root.eventtrackers || [],
    }
  } catch {
    return null
  }
})

watch(
  nativeCard,
  async (card) => {
    const image = card?.imageUrl ? absoluteMedia(card.imageUrl) : ''
    const icon = card?.iconUrl ? absoluteMedia(card.iconUrl) : ''
    nativeImages.value = {
      image: image.startsWith(location.origin + '/media/') ? image : card?.imageUrl ? await previewURL(card.imageUrl) : '',
      icon: icon.startsWith(location.origin + '/media/') ? icon : card?.iconUrl ? await previewURL(card.iconUrl) : '',
    }
  },
  { immediate: true },
)

const urlTabLabel = computed(() => {
  const raw = typeof props.bid.ext?.tab_behavior === 'string' ? props.bid.ext.tab_behavior : 'redirect_302'
  return TAB_LABEL[raw] || raw
})
</script>
