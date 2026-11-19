<template>
  <section>
    <h2 class="mb-1 font-display text-xl">Настройки {{ FORMAT_LABEL[format] }}</h2>
    <p class="mb-3 max-w-2xl text-sm text-white/45">
      API не отдаёт уже сохранённые настройки. Повторная запись вернёт конфликт, пока текущие не удалены.
    </p>

    <div v-if="saved" class="card mb-3">
      <p class="mb-2 text-xs uppercase tracking-wider text-white/40">Последний ответ создания</p>
      <pre class="overflow-auto font-mono text-xs text-pink-100">{{ pretty }}</pre>
    </div>

    <form v-if="format === 'url'" class="card grid gap-4" @submit.prevent="saveUrl">
      <Field label="Redirect URL">
        <input v-model="url.redirect_url" class="input" type="url" required />
      </Field>
      <Field label="Открытие">
        <select v-model="url.tab_behavior" class="input">
          <option v-for="item in TABS" :key="item" :value="item">{{ TAB_LABEL[item] }}</option>
        </select>
      </Field>
      <Actions :busy="busy" @remove="drop('url')" />
    </form>

    <form v-else-if="format === 'video'" class="card grid gap-4" @submit.prevent="saveVideo">
      <Field label="VAST URL">
        <input v-model="video.vast_url" class="input" type="url" required />
      </Field>
      <div class="grid gap-4 sm:grid-cols-2">
        <Field label="MIME, через запятую">
          <input v-model="video.mime_types" class="input" placeholder="video/mp4" />
        </Field>
        <Field label="Длительность, сек">
          <input v-model="video.duration" class="input" type="number" min="1" />
        </Field>
        <Field label="Ширина">
          <input v-model="video.width" class="input" type="number" min="1" />
        </Field>
        <Field label="Высота">
          <input v-model="video.height" class="input" type="number" min="1" />
        </Field>
        <Field label="Skip after, сек">
          <input v-model.number="video.skip_after" class="input" type="number" min="0" required />
        </Field>
        <Field label="Redirect URL">
          <input v-model="video.redirect_url" class="input" type="url" />
        </Field>
      </div>
      <label class="flex items-center gap-2 text-sm">
        <input v-model="video.is_vpaid" class="chk" type="checkbox" />
        VPAID
      </label>
      <Field label="Pixels, JSON">
        <textarea v-model="video.pixels" class="input min-h-20 font-mono" placeholder="[]" />
      </Field>
      <Actions :busy="busy" @remove="drop('video')" />
    </form>

    <form v-else-if="format === 'display'" class="card grid gap-4" @submit.prevent="saveDisplay">
      <div class="grid gap-4 sm:grid-cols-2">
        <Field label="Ширина">
          <input v-model.number="display.width" class="input" type="number" min="1" required />
        </Field>
        <Field label="Высота">
          <input v-model.number="display.height" class="input" type="number" min="1" required />
        </Field>
      </div>
      <div class="flex gap-4 text-sm">
        <label class="flex items-center gap-2"><input v-model="display.source" type="radio" value="image" /> Картинка</label>
        <label class="flex items-center gap-2"><input v-model="display.source" type="radio" value="iframe" /> iframe</label>
      </div>
      <template v-if="display.source === 'image'">
        <Field label="Image URL">
          <input v-model="display.image_url" class="input" required />
        </Field>
        <div class="grid gap-4 sm:grid-cols-2">
          <Field label="MIME">
            <input v-model="display.mime_type" class="input" required placeholder="image/jpeg" />
          </Field>
          <Field label="Redirect URL">
            <input v-model="display.redirect_url" class="input" required />
          </Field>
        </div>
        <Field label="Alt">
          <input v-model="display.alt_text" class="input" />
        </Field>
      </template>
      <Field v-else label="iframe URL">
        <input v-model="display.iframe_url" class="input" required />
      </Field>
      <Field label="Pixels, JSON">
        <textarea v-model="display.pixels" class="input min-h-20 font-mono" placeholder="[]" />
      </Field>
      <Actions :busy="busy" @remove="drop('display')" />
    </form>

    <form v-else class="card grid gap-4" @submit.prevent="saveNative">
      <div class="grid gap-4 sm:grid-cols-2">
        <Field label="Версия native">
          <input v-model="native.native_version" class="input" required placeholder="1.2" />
        </Field>
        <Field label="Link URL">
          <input v-model="native.link_url" class="input" type="url" required />
        </Field>
      </div>
      <Field label="Clicktrackers">
        <textarea v-model="native.clicktrackers" class="input min-h-20" placeholder="по одному URL в строке" />
      </Field>
      <Actions :busy="busy" @remove="drop('native')" />
    </form>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import type { Format } from '@/api/types'
import { FORMAT_LABEL, TAB_LABEL, TABS, parseJson, splitList } from '@/catalog'
import Actions from '@/components/SettingsActions.vue'
import Field from '@/components/Field.vue'

const props = defineProps<{ creativeId: string; format: Format }>()
const toast = useToast()
const busy = ref(false)
const saved = ref<unknown>(null)
const pretty = computed(() => JSON.stringify(saved.value, null, 2))

const url = reactive({ redirect_url: '', tab_behavior: 'redirect_302' as const })
const video = reactive({
  vast_url: '',
  mime_types: '',
  duration: '',
  width: '',
  height: '',
  skip_after: 0,
  redirect_url: '',
  is_vpaid: false,
  pixels: '',
})
const display = reactive({
  width: 300,
  height: 250,
  source: 'image' as 'image' | 'iframe',
  image_url: '',
  mime_type: '',
  alt_text: '',
  iframe_url: '',
  redirect_url: '',
  pixels: '',
})
const native = reactive({ native_version: '1.2', link_url: '', clicktrackers: '' })

const storageKey = computed(() => `dsp-settings:${props.creativeId}`)

function remember(value: unknown) {
  saved.value = value
  sessionStorage.setItem(storageKey.value, JSON.stringify(value))
}

function optionalNumber(raw: string) {
  if (raw === '' || raw == null) return null
  return Number(raw)
}

async function run(task: () => Promise<unknown>) {
  busy.value = true
  try {
    remember(await task())
    toast.success('Настройки записаны', { position: 'top-right' })
  } catch (err) {
    if (err instanceof SyntaxError) toast.error('Pixels должен быть JSON', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

function saveUrl() {
  return run(() =>
    demand.urlSettings.create({
      creative_id: props.creativeId,
      redirect_url: url.redirect_url.trim(),
      tab_behavior: url.tab_behavior,
    }),
  )
}

function saveVideo() {
  return run(() =>
    demand.videoSettings.create({
      creative_id: props.creativeId,
      vast_url: video.vast_url.trim(),
      mime_types: splitList(video.mime_types),
      duration: optionalNumber(video.duration),
      width: optionalNumber(video.width),
      height: optionalNumber(video.height),
      skip_after: video.skip_after,
      redirect_url: video.redirect_url.trim() || null,
      is_vpaid: video.is_vpaid,
      pixels: parseJson(video.pixels),
    }),
  )
}

function saveDisplay() {
  return run(() =>
    demand.displaySettings.create({
      creative_id: props.creativeId,
      width: display.width,
      height: display.height,
      image_url: display.source === 'image' ? display.image_url.trim() : null,
      mime_type: display.source === 'image' ? display.mime_type.trim() : null,
      alt_text: display.alt_text.trim() || null,
      iframe_url: display.source === 'iframe' ? display.iframe_url.trim() : null,
      redirect_url: display.source === 'image' ? display.redirect_url.trim() : null,
      pixels: parseJson(display.pixels),
    }),
  )
}

function saveNative() {
  return run(() =>
    demand.nativeSettings.create({
      creative_id: props.creativeId,
      native_version: native.native_version.trim(),
      link_url: native.link_url.trim(),
      clicktrackers: splitList(native.clicktrackers),
    }),
  )
}

async function drop(kind: Format) {
  if (!window.confirm('Удалить настройки креатива?')) return
  const call = {
    url: () => demand.urlSettings.remove(props.creativeId),
    video: () => demand.videoSettings.remove(props.creativeId),
    display: () => demand.displaySettings.remove(props.creativeId),
    native: () => demand.nativeSettings.remove(props.creativeId),
  }[kind]
  await call()
  saved.value = null
  sessionStorage.removeItem(storageKey.value)
  toast.success('Настройки удалены', { position: 'top-right' })
}

onMounted(() => {
  const raw = sessionStorage.getItem(storageKey.value)
  if (!raw) return
  try {
    saved.value = JSON.parse(raw)
  } catch {
    sessionStorage.removeItem(storageKey.value)
  }
})
</script>
