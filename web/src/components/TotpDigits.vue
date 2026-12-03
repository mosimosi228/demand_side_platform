<template>
  <div class="flex flex-wrap items-center justify-center gap-2" role="group" aria-label="Код из приложения">
    <template v-for="index in 6" :key="index">
    <span v-if="split && index === 4" class="px-1 text-lg text-white/35" aria-hidden="true">-</span>
    <input
      :ref="(el) => setBox(index - 1, el)"
      :value="digit(index - 1)"
      class="totp-digit"
      inputmode="numeric"
      pattern="[0-9]*"
      maxlength="1"
      :autocomplete="index === 1 ? 'one-time-code' : 'off'"
      :aria-label="`Цифра ${index}`"
      @input="onInput(index - 1, $event)"
      @keydown="onKey(index - 1, $event)"
      @paste.prevent="onPaste(index - 1, $event)"
    />
    </template>
  </div>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'

defineProps<{ split?: boolean }>()

const model = defineModel<string>({ default: '' })
const cells = ref<string[]>(['', '', '', '', '', ''])
const boxes: HTMLInputElement[] = []

watch(
  model,
  (value) => {
    const digits = value.replace(/\D/g, '').slice(0, 6)
    if (digits === cells.value.join('')) return
    cells.value = Array.from({ length: 6 }, (_, index) => digits[index] ?? '')
  },
  { immediate: true },
)

function setBox(index: number, el: unknown) {
  if (el instanceof HTMLInputElement) boxes[index] = el
}

function digit(index: number) {
  return cells.value[index] ?? ''
}

function commit(next: string[], focusAt: number) {
  cells.value = next
  model.value = next.join('')
  void nextTick(() => boxes[Math.min(focusAt, 5)]?.focus())
}

function write(index: number, raw: string) {
  const digits = raw.replace(/\D/g, '')
  const next = cells.value.slice()
  if (!digits) {
    next[index] = ''
    commit(next, index)
    return
  }
  digits.split('').forEach((item, offset) => {
    if (index + offset < 6) next[index + offset] = item
  })
  commit(next, Math.min(index + digits.length, 5))
}

function onInput(index: number, event: Event) {
  const target = event.target
  if (!(target instanceof HTMLInputElement)) return
  write(index, target.value)
}

function onKey(index: number, event: KeyboardEvent) {
  if (event.key !== 'Backspace' || digit(index)) return
  event.preventDefault()
  write(Math.max(index - 1, 0), '')
}

function onPaste(index: number, event: ClipboardEvent) {
  write(index, event.clipboardData?.getData('text') ?? '')
}

function focus() {
  const at = Math.min(model.value.replace(/\D/g, '').length, 5)
  boxes[at]?.focus()
}

defineExpose({ focus })
</script>

<style scoped>
.totp-digit {
  width: 3rem;
  height: 3.5rem;
  border-radius: 0.75rem;
  border: 1px solid var(--hairline);
  background: var(--color-input);
  color: var(--color-fg);
  box-shadow: var(--shadow-inset);
  text-align: center;
  font-family: var(--font-mono);
  font-size: 1.5rem;
  line-height: 1;
}
.totp-digit:focus {
  outline: none;
  border-color: color-mix(in oklab, var(--color-pink-2) 70%, transparent);
  box-shadow: var(--shadow-inset), 0 0 0 3px color-mix(in oklab, var(--color-pink) 18%, transparent);
}
</style>
