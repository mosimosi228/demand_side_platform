<template>
  <div class="macro-field">
    <div class="input macro-shell" :class="{ 'macro-shell-multi': multiline }">
      <div ref="back" class="macro-back" aria-hidden="true" v-html="html" />
      <textarea
        v-if="multiline"
        ref="field"
        class="macro-face"
        :value="modelValue"
        :required="required"
        :placeholder="placeholder"
        spellcheck="false"
        @input="onInput"
        @scroll="syncScroll"
      />
      <input
        v-else
        ref="field"
        class="macro-face"
        type="text"
        :value="modelValue"
        :required="required"
        :placeholder="placeholder"
        spellcheck="false"
        @input="onInput"
        @scroll="syncScroll"
      />
    </div>
    <div class="macro-rail">
      <button type="button" class="macro-rail-nav" :disabled="!canPrev" aria-label="Предыдущие макросы" @mousedown.prevent="slide(-1)">
        <ChevronLeftIcon class="h-4 w-4" />
      </button>
      <div ref="rail" class="macro-rail-track" @scroll="measure">
        <button
          v-for="item in macros"
          :key="item.name"
          type="button"
          class="macro-chip"
          @mousedown.prevent="insert(item.name)"
        >
          <span class="font-mono text-cyan-300">{{ '{' + item.name + '}' }}</span>
          <span>{{ item.hint }}</span>
        </button>
      </div>
      <button type="button" class="macro-rail-nav" :disabled="!canNext" aria-label="Следующие макросы" @mousedown.prevent="slide(1)">
        <ChevronRightIcon class="h-4 w-4" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

const props = defineProps<{
  modelValue: string
  multiline?: boolean
  required?: boolean
  placeholder?: string
}>()

const emit = defineEmits<{ 'update:modelValue': [string] }>()

const macros = [
  { name: 'cost', hint: 'цена события, USD' },
  { name: 'cpm', hint: 'ставка за тысячу' },
  { name: 'payment_model', hint: 'per_show или per_click' },
  { name: 'site_id', hint: 'id площадки' },
  { name: 'spot_id', hint: 'id места' },
  { name: 'domain', hint: 'домен' },
  { name: 'bundle', hint: 'bundle приложения' },
  { name: 'source', hint: 'id источника' },
  { name: 'country', hint: 'код страны' },
  { name: 'region', hint: 'регион' },
  { name: 'city', hint: 'город' },
  { name: 'device_type', hint: 'тип устройства' },
  { name: 'os', hint: 'операционная система' },
  { name: 'ua', hint: 'User-Agent' },
]

const known = new Set(macros.map((item) => item.name))
const field = ref<HTMLInputElement | HTMLTextAreaElement | null>(null)
const back = ref<HTMLElement | null>(null)
const rail = ref<HTMLElement | null>(null)
const canPrev = ref(false)
const canNext = ref(false)

const html = computed(() => highlight(props.modelValue || ''))

function escapeHtml(value: string) {
  return value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

function highlight(raw: string) {
  const re = /\{([^{}]+)\}/g
  let out = ''
  let last = 0
  for (const match of raw.matchAll(re)) {
    const index = match.index ?? 0
    out += escapeHtml(raw.slice(last, index))
    const cls = known.has(match[1]) ? 'macro-known' : 'macro-bad'
    out += `<span class="${cls}">${escapeHtml(match[0])}</span>`
    last = index + match[0].length
  }
  out += escapeHtml(raw.slice(last))
  if (raw.endsWith('\n')) out += '<br>'
  return out
}

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).value)
}

function syncScroll() {
  const node = field.value
  const layer = back.value
  if (!node || !layer) return
  layer.scrollTop = node.scrollTop
  layer.scrollLeft = node.scrollLeft
}

function measure() {
  const node = rail.value
  if (!node) return
  canPrev.value = node.scrollLeft > 2
  canNext.value = node.scrollLeft + node.clientWidth < node.scrollWidth - 2
}

function slide(dir: number) {
  const node = rail.value
  if (!node) return
  node.scrollBy({ left: dir * Math.max(140, node.clientWidth * 0.75), behavior: 'smooth' })
}

let railObserver: ResizeObserver | null = null

onMounted(() => {
  const node = rail.value
  if (!node) return
  railObserver = new ResizeObserver(() => measure())
  railObserver.observe(node)
  nextTick(measure)
})

onBeforeUnmount(() => {
  railObserver?.disconnect()
})

function insert(name: string) {
  const node = field.value
  const token = `{${name}}`
  const value = props.modelValue || ''
  const start = node?.selectionStart ?? value.length
  const end = node?.selectionEnd ?? value.length
  emit('update:modelValue', value.slice(0, start) + token + value.slice(end))
  requestAnimationFrame(() => {
    const input = field.value
    if (!input) return
    const pos = start + token.length
    input.focus()
    input.setSelectionRange(pos, pos)
  })
}
</script>
