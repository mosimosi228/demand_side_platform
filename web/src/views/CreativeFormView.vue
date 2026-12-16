<template>
  <div class="mx-auto" :class="format === 'native' ? 'max-w-5xl' : 'max-w-3xl'">
    <PageHeader
      kicker="Объявление"
      :title="editing ? form.name || 'Объявление' : 'Новое объявление'"
      subtitle="Объявление, которое увидит человек."
    >
      <router-link :to="`/campaigns/${campaignId}`" class="btn btn-ghost">К кампании</router-link>
    </PageHeader>
    <p v-if="loading" class="text-sm text-white/45">Загрузка…</p>
    <form v-else class="grid gap-4" @submit.prevent="submit">
      <div class="flex justify-end">
        <button class="btn btn-primary" :disabled="busy || !format">{{ busy ? 'Сохранение…' : editing ? 'Сохранить' : '+ Создать' }}</button>
      </div>
      <div class="card grid gap-4">
      <div class="grid items-end gap-4 sm:grid-cols-2">
        <Field label="Статус" :hint="statusHint">
          <SelectField v-model="form.status" :options="statusFieldOptions" :allow-empty="false" :disabled="statusLocked" />
        </Field>
        <Field label="Вес" hint="Доля в ротации кампании. Больше — чаще.">
          <input v-model.number="form.weight" class="input" type="number" min="1" step="1" required />
        </Field>
        <Field label="Старт" hint="С этого времени креатив в ротации.">
          <DateField v-model="form.start_at" time placeholder="дд.мм.гггг чч:мм" />
        </Field>
        <Field label="Окончание" hint="Пусто — без даты окончания.">
          <DateField v-model="form.end_at" time placeholder="дд.мм.гггг чч:мм" />
        </Field>
      </div>
      <Field label="Название">
        <input v-model="form.name" class="input" maxlength="120" :placeholder="namePlaceholder" />
      </Field>
      <Field label="Позиция">
        <TargetSelect v-model="form.positions" :options="AD_POSITIONS" placeholder="Неизвестно" />
      </Field>
      <Field label="Целевая ссылка" hint="Конечная страница">
        <input v-model="form.target_url" class="input" type="url" required placeholder="https://" />
      </Field>
      <Field label="Домены рекламодателя" hint="По одному в строке">
        <textarea v-model="form.adomain" class="input min-h-20" placeholder="shop.ru" />
      </Field>

      <template v-if="format === 'url'">
        <h2 class="font-display text-xl">Переход</h2>
        <div class="grid items-end gap-4 sm:grid-cols-2">
          <Field label="URL перехода" hint="Куда редиректить после клика.">
            <MacroField v-model="url.redirect_url" required placeholder="https://" />
          </Field>
          <Field label="Открытие" hint="Сразу 302 или промежуточная страница.">
            <SelectField v-model="url.tab_behavior" :options="tabOptions" :allow-empty="false" />
          </Field>
        </div>
      </template>

      <template v-else-if="format === 'video'">
        <h2 class="font-display text-xl">Видео</h2>
        <Field label="Источник" hint="Файл ролика или VAST link.">
          <SelectField v-model="video.source" :options="videoSourceOptions" :allow-empty="false" @change="onVideoSource" />
        </Field>
        <template v-if="video.source === 'file'">
          <MediaUpload
            ref="videoMedia"
            kind="video"
            :url="video.vast_url"
            :mime="video.mime_types"
            :width="Number(video.width) || undefined"
            :height="Number(video.height) || undefined"
            :duration="video.duration === '' ? null : Number(video.duration)"
            @meta="onVideoMeta"
          />
          <p class="text-sm text-white/55">MIME {{ video.mime_types || 'появится из файла' }}</p>
        </template>
        <template v-else>
          <Field label="VAST link" hint="Ссылка на VAST. MIME, размер, длительность и VPAID читаются из тега.">
            <div class="flex items-end gap-2">
              <input v-model="video.vast_url" class="input min-w-0 flex-1" type="url" required placeholder="https://" />
              <button type="button" class="btn btn-ghost shrink-0" :disabled="vastBusy || !video.vast_url.trim()" @click="loadVast">
                {{ vastBusy ? 'Загрузка…' : 'Загрузить' }}
              </button>
            </div>
          </Field>
          <p v-if="video.mime_types || video.duration || video.width" class="text-sm text-white/55">
            MIME {{ video.mime_types || '—' }}
            <template v-if="video.duration"> · {{ video.duration }} с</template>
            <template v-if="video.width && video.height"> · {{ video.width }}×{{ video.height }}</template>
          </p>
          <p v-if="video.is_vpaid" class="text-sm text-pink-200">VPAID — внутри тега есть VPAID</p>
        </template>
        <div class="grid items-end gap-4 sm:grid-cols-2">
          <Field label="Placement" hint="Где стоит видеореклама.">
            <SelectField v-model="video.placement" :options="videoPlacementOptions" :allow-empty="false" />
          </Field>
          <Field label="Linear" hint="В потоке видео или поверх него.">
            <SelectField v-model="video.linearity" :options="videoLinearOptions" :allow-empty="false" />
          </Field>
          <Field label="Start delay" hint="Секунды. 0 — до ролика.">
            <input v-model.number="video.start_delay" class="input" type="number" step="1" required />
          </Field>
          <Field label="Pod" hint="Позиция ролика в подкасте.">
            <input v-model.number="video.pod_seq" class="input" type="number" step="1" required />
          </Field>
          <Field label="Skip, сек" hint="Через сколько секунд можно пропустить. 0 — сразу.">
            <input v-model.number="video.skip_after" class="input" type="number" min="0" required />
          </Field>
          <Field label="Клик по ролику" hint="Необязательный URL.">
            <MacroField v-model="video.redirect_url" placeholder="https://" />
          </Field>
        </div>
        <Field label="Пиксели показа" hint="URL по одному в строке.">
          <MacroField v-model="video.pixels" multiline placeholder="https://" />
        </Field>
      </template>

      <template v-else-if="format === 'display'">
        <h2 class="font-display text-xl">Баннер</h2>
        <Field label="Источник" :hint="displaySourceHint">
          <SelectField v-model="display.source" :options="displaySourceOptions" :allow-empty="false" />
        </Field>
        <template v-if="display.source === 'xhtml'">
          <Field label="XHTML">
            <textarea v-model="display.xhtml" class="input min-h-40 font-mono text-xs" required placeholder="<a href=&quot;https://&quot;><img src=&quot;https://&quot; width=&quot;300&quot; height=&quot;250&quot;></a>" />
          </Field>
        </template>
        <template v-else-if="display.source === 'image'">
          <MediaUpload
            ref="bannerMedia"
            kind="image"
            :url="display.image_url"
            :mime="display.mime_type"
            :width="display.width"
            :height="display.height"
            @meta="onBannerMeta"
          />
          <div class="grid items-end gap-4 sm:grid-cols-2">
            <Field label="Клик" hint="URL перехода с баннера.">
              <MacroField v-model="display.redirect_url" required placeholder="https://" />
            </Field>
            <Field label="Alt" hint="Текст, если картинка не загрузилась.">
              <input v-model="display.alt_text" class="input" />
            </Field>
          </div>
        </template>
        <template v-else>
          <div class="grid items-end gap-4 sm:grid-cols-2">
            <Field label="Размер" hint="Стандарт IAB.">
              <SelectField
                :model-value="`${display.width}x${display.height}`"
                :options="bannerSizeOptions"
                :allow-empty="false"
                @update:model-value="(value) => onBannerSize(String(value))"
              />
            </Field>
            <Field label="iframe URL">
              <input v-model="display.iframe_url" class="input" type="url" required placeholder="https://" />
            </Field>
          </div>
          <div v-if="iframeFrame" class="overflow-auto rounded-2xl border border-white/10 bg-input p-4">
            <iframe
              :src="iframeFrame"
              :style="{ width: `${display.width}px`, height: `${display.height}px` }"
              class="mx-auto block border-0 bg-white"
              sandbox="allow-scripts"
              title="Превью iframe"
            />
          </div>
          <p v-else-if="editing" class="text-sm text-white/45">Превью iframe есть у сохранённого активного или выключенного объявления.</p>
        </template>
        <Field label="Пиксели показа" hint="URL по одному в строке.">
          <MacroField v-model="display.pixels" multiline placeholder="https://" />
        </Field>
      </template>

      <template v-else-if="format === 'native'">
        <h2 class="font-display text-xl">Native</h2>
        <Field label="Ссылка" hint="Куда ведёт клик по объявлению.">
          <MacroField v-model="native.link_url" required placeholder="https://" />
        </Field>
        <Field label="Click trackers" hint="URL по одному в строке.">
          <MacroField v-model="native.clicktrackers" multiline placeholder="https://" />
        </Field>
        <NativeAssets
          ref="nativeAssets"
          :campaign-id="campaignId"
          :creative-id="editing ? creativeId : ''"
          :link-url="native.link_url"
          :clicktrackers="native.clicktrackers"
        />
      </template>

      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import axios from 'axios'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { allPages, demand } from '@/api/demand'
import type { Creative, Format, Status, TabBehavior } from '@/api/types'
import { allowed } from '@/api/access'
import { resolveMedia } from '@/api/preview'
import { AD_POSITIONS, IAB_BANNER_SIZES, STATUS_LABEL, TAB_LABEL, TABS, VIDEO_LINEAR, VIDEO_PLACEMENTS, adSizeKey, findAdSize, splitList, statusChoices, statusFieldLocked, targetOptionLabel } from '@/catalog'
import TargetSelect from '@/components/TargetSelect.vue'
import NativeAssets from '@/components/campaign/NativeAssets.vue'
import DateField from '@/components/DateField.vue'
import Field from '@/components/Field.vue'
import MacroField from '@/components/MacroField.vue'
import MediaUpload from '@/components/MediaUpload.vue'
import PageHeader from '@/components/PageHeader.vue'
import SelectField from '@/components/SelectField.vue'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const busy = ref(false)
const loading = ref(true)
const format = ref<Format | ''>('')
const settingsReady = ref(false)
const campaignId = computed(() => String(route.params.campaignId))
const creativeId = computed(() => String(route.params.id || ''))
const editing = computed(() => route.path.endsWith('/edit') && Boolean(route.params.id))
const savedStatus = ref<Status>('moderated')
const canModerate = computed(() => allowed('campaign.moderate_status'))
const statusOptions = computed(() => statusChoices(editing.value ? savedStatus.value : '', canModerate.value, !editing.value))
const statusFieldOptions = computed(() => statusOptions.value.map((item) => ({ value: item, title: STATUS_LABEL[item] })))
const tabOptions = TABS.map((item) => ({ value: item, title: TAB_LABEL[item] }))
const videoSourceOptions = [
  { value: 'file', title: 'Файл' },
  { value: 'vast', title: 'VAST link' },
]
const videoPlacementOptions = VIDEO_PLACEMENTS.map((item) => ({ value: item.id, title: targetOptionLabel(item) }))
const videoLinearOptions = VIDEO_LINEAR.map((item) => ({ value: item.id, title: targetOptionLabel(item) }))
const displaySourceChoices = [
  { value: 'image', title: 'Картинка' },
  { value: 'iframe', title: 'iframe' },
  { value: 'xhtml', title: 'XHTML' },
]
const bannerSizeOptions = IAB_BANNER_SIZES.map((item) => ({
  value: adSizeKey(item),
  title: `${item.w}×${item.h} · ${item.name}`,
}))
const statusLocked = computed(() => statusFieldLocked(editing.value ? savedStatus.value : '', canModerate.value, !editing.value))
const statusHint = computed(() => {
  if (!editing.value) return 'Новое объявление уходит на модерацию.'
  if (canModerate.value) return ''
  if (savedStatus.value === 'active' || savedStatus.value === 'inactive') return 'Включить или выключить. На модерацию не отправляет.'
  return 'Сохранение отправит на модерацию.'
})

const form = reactive({
  name: '',
  positions: AD_POSITIONS.map((item) => item.id),
  status: 'moderated' as Status,
  weight: 1,
  start_at: new Date().toISOString(),
  end_at: '',
  target_url: '',
  adomain: '',
})
const url = reactive({ redirect_url: '', tab_behavior: 'redirect_302' as TabBehavior })
const video = reactive({
  source: 'file' as 'file' | 'vast',
  vast_url: '',
  mime_types: '',
  duration: '',
  width: '',
  height: '',
  skip_after: 0,
  placement: 1,
  linearity: 1,
  start_delay: 0,
  pod_seq: 0,
  redirect_url: '',
  is_vpaid: false,
  pixels: '',
})
const vastBusy = ref(false)
const vastInspected = ref('')
const display = reactive({
  width: 300,
  height: 250,
  source: 'image' as 'image' | 'iframe' | 'xhtml',
  image_url: '',
  mime_type: 'image/jpeg',
  alt_text: '',
  iframe_url: '',
  redirect_url: '',
  xhtml: '',
  pixels: '',
})
const siblings = ref<Creative[]>([])
const namePlaceholder = computed(() => `${kindName()} #${creativeNumber(siblings.value)}`)
const savedIframeURL = ref('')
const savedDisplayKind = ref<'' | 'iframe' | 'banner'>('')
const displaySourceOptions = computed(() => {
  if (!editing.value || !savedDisplayKind.value) return displaySourceChoices
  if (savedDisplayKind.value === 'iframe') return displaySourceChoices.filter((item) => item.value === 'iframe')
  return displaySourceChoices.filter((item) => item.value !== 'iframe')
})
const displaySourceHint = computed(() =>
  editing.value && savedDisplayKind.value ? 'Тип iframe задаётся при создании.' : 'Картинка, iframe или фрагмент XHTML.',
)
const iframeFrame = computed(() => {
  if (!editing.value || display.source !== 'iframe') return ''
  if (savedStatus.value !== 'active' && savedStatus.value !== 'inactive') return ''
  return savedIframeURL.value
})
const native = reactive({ link_url: '', clicktrackers: '' })
const nativeAssets = ref<{ save: (creativeId: string) => Promise<void> } | null>(null)
const bannerMedia = ref<{ file: () => Promise<File | null> } | null>(null)
const videoMedia = ref<{ file: () => Promise<File | null> } | null>(null)

function kindName() {
  if (format.value === 'display') return display.source === 'iframe' ? 'Frame' : 'Banner'
  if (format.value === 'video') return 'Video'
  if (format.value === 'native') return 'Native'
  if (format.value === 'url') return 'URL'
  return 'Ad'
}

function creativeNumber(rows: Creative[]) {
  const ordered = [...rows].sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at) || a.id.localeCompare(b.id))
  if (editing.value) {
    const index = ordered.findIndex((row) => row.id === creativeId.value)
    if (index >= 0) return index + 1
  }
  return ordered.length + 1
}

function escapeAttr(value: string) {
  return value.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')
}

function bannerMarkup() {
  const href = escapeAttr(display.redirect_url.trim() || 'https://')
  const stored = display.image_url.trim()
  const src = escapeAttr(resolveMedia(stored) || stored)
  const alt = escapeAttr(display.alt_text.trim())
  const pixels = splitList(display.pixels)
    .map((url) => `<img src="${escapeAttr(url)}" width="1" height="1" alt="">`)
    .join('')
  return `<a href="${href}"><img src="${src}" width="${display.width}" height="${display.height}" alt="${alt}"></a>${pixels}`
}

watch(
  () => display.source,
  (next, prev) => {
    if (next === 'xhtml' && prev === 'image') display.xhtml = bannerMarkup()
  },
)

function onBannerSize(key: string) {
  const size = findAdSize(key, IAB_BANNER_SIZES)
  display.width = size.w
  display.height = size.h
}

function onBannerMeta(meta: { mime: string; width: number; height: number }) {
  display.width = meta.width
  display.height = meta.height
  if (meta.mime) display.mime_type = meta.mime
}

function onVideoMeta(meta: { mime: string; width: number; height: number; duration: number | null }) {
  video.width = String(meta.width)
  video.height = String(meta.height)
  video.duration = meta.duration == null ? '' : String(meta.duration)
  if (meta.mime) video.mime_types = meta.mime
}

function isVideoFileURL(url: string) {
  const raw = url.trim()
  if (raw.toLowerCase().startsWith('cdn://')) {
    const path = raw.slice(6).split(/[?#]/)[0].toLowerCase()
    return path.endsWith('.mp4') || path.endsWith('.webm')
  }
  try {
    const path = new URL(raw, 'http://local').pathname.toLowerCase()
    return path.includes('/media/') && (path.endsWith('.mp4') || path.endsWith('.webm'))
  } catch {
    return false
  }
}

function onVideoSource() {
  video.is_vpaid = false
  vastInspected.value = ''
  if (video.source === 'vast' && isVideoFileURL(video.vast_url)) {
    video.vast_url = ''
    video.mime_types = ''
    video.duration = ''
    video.width = ''
    video.height = ''
  }
  if (video.source === 'file' && video.vast_url && !isVideoFileURL(video.vast_url)) {
    video.vast_url = ''
    video.mime_types = ''
    video.duration = ''
    video.width = ''
    video.height = ''
  }
}

async function loadVast() {
  const url = video.vast_url.trim()
  if (!url) {
    toast.error('Укажите VAST link', { position: 'top-right' })
    return
  }
  vastBusy.value = true
  try {
    const row = await demand.videoSettings.inspect(url)
    video.vast_url = url
    video.mime_types = (row.mime_types || []).join(', ')
    video.duration = row.duration == null ? '' : String(row.duration)
    video.width = row.width == null ? '' : String(row.width)
    video.height = row.height == null ? '' : String(row.height)
    video.is_vpaid = row.is_vpaid
    vastInspected.value = url
  } finally {
    vastBusy.value = false
  }
}

watch(
  () => video.vast_url,
  (url) => {
    if (video.source === 'vast' && url.trim() !== vastInspected.value) {
      video.is_vpaid = false
    }
  },
)

function missing(err: unknown) {
  return axios.isAxiosError(err) && err.response?.status === 404
}

function lines(value: unknown) {
  if (value == null || value === '') return ''
  if (Array.isArray(value)) return value.map(String).join('\n')
  if (typeof value === 'string') return value
  return JSON.stringify(value, null, 2)
}

function pixels(raw: string) {
  const text = raw.trim()
  if (!text) return null
  if (text.startsWith('[') || text.startsWith('{')) {
    try {
      const parsed = JSON.parse(text)
      if (parsed && typeof parsed === 'object') return parsed
    } catch {
      // список URL, в котором есть макрос
    }
  }
  return splitList(text)
}

function optionalNumber(raw: string) {
  if (raw === '' || raw == null) return null
  return Number(raw)
}

async function loadSettings(id: string) {
  try {
    if (format.value === 'url') {
      const row = await demand.urlSettings.get(id)
      url.redirect_url = row.redirect_url
      url.tab_behavior = row.tab_behavior
    } else if (format.value === 'video') {
      const row = await demand.videoSettings.get(id)
      video.vast_url = row.vast_url
      video.source = isVideoFileURL(row.vast_url) ? 'file' : 'vast'
      video.is_vpaid = row.is_vpaid
      vastInspected.value = video.source === 'vast' ? row.vast_url : ''
      video.mime_types = (row.mime_types || []).join(', ')
      video.duration = row.duration == null ? '' : String(row.duration)
      video.width = row.width == null ? '' : String(row.width)
      video.height = row.height == null ? '' : String(row.height)
      video.skip_after = row.skip_after
      video.placement = row.placement || 1
      video.linearity = row.linearity || 1
      video.start_delay = row.start_delay || 0
      video.pod_seq = row.pod_seq || 0
      video.redirect_url = row.redirect_url || ''
      video.pixels = lines(row.pixels)
    } else if (format.value === 'display') {
      const row = await demand.displaySettings.get(id)
      display.width = row.width
      display.height = row.height
      display.source = row.iframe_url ? 'iframe' : 'image'
      display.image_url = row.image_url || ''
      display.mime_type = row.mime_type || 'image/jpeg'
      display.alt_text = row.alt_text || ''
      display.iframe_url = row.iframe_url || ''
      display.redirect_url = row.redirect_url || ''
      display.xhtml = ''
      display.pixels = lines(row.pixels)
      savedIframeURL.value = row.iframe_url || ''
      savedDisplayKind.value = row.iframe_url ? 'iframe' : 'banner'
    } else if (format.value === 'native') {
      const row = await demand.nativeSettings.get(id)
      native.link_url = row.link_url
      native.clicktrackers = (row.clicktrackers || []).join('\n')
    }
    settingsReady.value = true
  } catch (err) {
    if (!missing(err)) throw err
    settingsReady.value = false
  }
}

async function prepareMedia() {
  if (format.value === 'video') {
    if (video.source === 'file') {
      const file = await videoMedia.value?.file()
      if (file) {
        const stored = await demand.uploads.create(file)
        video.vast_url = stored.url
        video.mime_types = file.type || stored.mime
      }
      video.is_vpaid = false
      if (!video.vast_url || !isVideoFileURL(video.vast_url)) {
        toast.error('Выберите ролик', { position: 'top-right' })
        return false
      }
    } else {
      video.vast_url = video.vast_url.trim()
      if (!video.vast_url || isVideoFileURL(video.vast_url)) {
        toast.error('Укажите VAST link', { position: 'top-right' })
        return false
      }
    }
  }
  if (format.value === 'display' && display.source === 'image') {
    const file = await bannerMedia.value?.file()
    if (file) {
      const stored = await demand.uploads.create(file)
      display.image_url = stored.url
      display.mime_type = file.type || stored.mime
    }
    if (!display.image_url) {
      toast.error('Выберите картинку', { position: 'top-right' })
      return false
    }
  }
  if (format.value === 'display' && display.source === 'xhtml' && !display.xhtml.trim()) {
    toast.error('Вставьте XHTML', { position: 'top-right' })
    return false
  }
  if (format.value === 'display' && display.source === 'iframe' && !display.iframe_url.trim()) {
    toast.error('Укажите iframe URL', { position: 'top-right' })
    return false
  }
  return true
}

async function saveSettings(id: string) {
  if (format.value === 'url') {
    const body = { creative_id: id, redirect_url: url.redirect_url.trim(), tab_behavior: url.tab_behavior }
    if (settingsReady.value) await demand.urlSettings.update(id, body)
    else await demand.urlSettings.create(body)
  } else if (format.value === 'video') {
    const body = {
      creative_id: id,
      vast_url: video.vast_url.trim(),
      mime_types: splitList(video.mime_types),
      duration: optionalNumber(video.duration),
      width: optionalNumber(video.width),
      height: optionalNumber(video.height),
      skip_after: video.skip_after,
      placement: video.placement,
      linearity: video.linearity,
      start_delay: video.start_delay,
      pod_seq: video.pod_seq,
      redirect_url: video.redirect_url.trim() || null,
      is_vpaid: video.is_vpaid,
      pixels: pixels(video.pixels),
    }
    if (settingsReady.value) await demand.videoSettings.update(id, body)
    else await demand.videoSettings.create(body)
  } else if (format.value === 'display') {
    const image = display.source === 'image'
    const xhtml = display.source === 'xhtml'
    const body = {
      creative_id: id,
      width: display.width,
      height: display.height,
      image_url: image ? display.image_url.trim() : null,
      mime_type: image ? display.mime_type : null,
      alt_text: image ? display.alt_text.trim() || null : null,
      iframe_url: display.source === 'iframe' ? display.iframe_url.trim() : null,
      redirect_url: image ? display.redirect_url.trim() : null,
      xhtml: xhtml ? display.xhtml.trim() : null,
      pixels: pixels(display.pixels),
    }
    const row = settingsReady.value
      ? await demand.displaySettings.update(id, body)
      : await demand.displaySettings.create(body)
    if (xhtml) {
      display.source = 'image'
      display.xhtml = ''
      display.width = row.width
      display.height = row.height
      display.image_url = row.image_url || ''
      display.mime_type = row.mime_type || 'image/jpeg'
      display.alt_text = row.alt_text || ''
      display.iframe_url = ''
      display.redirect_url = row.redirect_url || ''
      display.pixels = lines(row.pixels)
      savedIframeURL.value = ''
      savedDisplayKind.value = 'banner'
    } else if (display.source === 'iframe') {
      savedIframeURL.value = display.iframe_url.trim()
      savedDisplayKind.value = 'iframe'
    } else {
      savedIframeURL.value = ''
      savedDisplayKind.value = 'banner'
    }
  } else if (format.value === 'native') {
    const body = {
      creative_id: id,
      native_version: '1.2',
      link_url: native.link_url.trim(),
      clicktrackers: splitList(native.clicktrackers),
    }
    if (settingsReady.value) await demand.nativeSettings.update(id, body)
    else await demand.nativeSettings.create(body)
  }
  settingsReady.value = true
  return true
}

async function submit() {
  const start = form.start_at
  const end = form.end_at
  if (end && new Date(end) <= new Date(start)) {
    toast.error('Окончание должно быть позже начала', { position: 'top-right' })
    return
  }
  if (!form.name.trim()) siblings.value = await allPages((page) => demand.creatives.list(campaignId.value, page, 200))
  const name = form.name.trim() || namePlaceholder.value
  form.name = name
  if (!form.positions.length) form.positions = [0]
  const body = {
    campaign_id: campaignId.value,
    name,
    positions: form.positions,
    status: form.status,
    weight: form.weight,
    start_at: start,
    end_at: end,
    target_url: form.target_url.trim(),
    adomain: splitList(form.adomain),
  }
  if (!(await prepareMedia())) return
  busy.value = true
  try {
    if (!editing.value) {
      const row = await demand.creatives.create(body)
      try {
        if (!(await saveSettings(row.id))) {
          await demand.creatives.remove(row.id)
          savedDisplayKind.value = ''
          return
        }
      } catch (err) {
        await demand.creatives.remove(row.id)
        savedDisplayKind.value = ''
        throw err
      }
      if (format.value === 'native') {
        try {
          await nativeAssets.value?.save(row.id)
        } catch (err) {
          router.replace(`/campaigns/${campaignId.value}/creatives/${row.id}/edit`)
          throw err
        }
      }
      toast.success('Объявление создано', { position: 'top-right' })
      router.push(`/campaigns/${campaignId.value}/creatives/${row.id}/edit`)
      return
    }
    if (!(await saveSettings(creativeId.value))) return
    if (format.value === 'native') await nativeAssets.value?.save(creativeId.value)
    await demand.creatives.update(creativeId.value, body)
    toast.success('Объявление сохранено', { position: 'top-right' })
    router.push(`/campaigns/${campaignId.value}/creatives/${creativeId.value}/edit`)
  } catch (err) {
    if (err instanceof SyntaxError) toast.error('Счётчики указаны неверно', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  try {
    const campaign = await demand.campaigns.get(campaignId.value)
    format.value = campaign.format
    siblings.value = await allPages((page) => demand.creatives.list(campaignId.value, page, 200))
    if (!editing.value) return
    const row = await demand.creatives.get(creativeId.value)
    savedStatus.value = row.status
    form.name = row.name || ''
    form.positions = row.positions || []
    form.status = row.status
    form.weight = row.weight
    form.start_at = row.start_at
    form.end_at = row.end_at || ''
    form.target_url = row.target_url
    form.adomain = (row.adomain || []).join('\n')
    await loadSettings(row.id)
  } finally {
    loading.value = false
  }
})
</script>
