<template>
  <VueDatePicker
    v-model="picker"
    class="dsp-datepicker"
    :class="{ 'dsp-datepicker-inline': inline }"
    :range="range"
    :inline="inline"
    :dark="isDark"
    :auto-apply="true"
    :time-config="timeConfig"
    :formats="formats"
    :placeholder="placeholder"
    :clearable="!range"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { VueDatePicker } from '@vuepic/vue-datepicker'
import { isDark } from '@/theme'

const props = withDefaults(
  defineProps<{
    modelValue: string | { from: string; to: string }
    range?: boolean
    inline?: boolean
    time?: boolean
    placeholder?: string
  }>(),
  { range: false, inline: false, time: false, placeholder: '' },
)
const emit = defineEmits<{ 'update:modelValue': [string | { from: string; to: string }] }>()

const timeConfig = computed(() => ({ enableTimePicker: props.time, is24: true }))
const formats = computed(() => ({ input: props.time ? 'dd.MM.yyyy HH:mm' : 'dd.MM.yyyy' }))

function ymd(date: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

function parseYmd(value: string) {
  const [year, month, day] = value.split('-').map(Number)
  if (!year || !month || !day) return null
  return new Date(year, month - 1, day)
}

const picker = computed({
  get(): Date | Date[] | null {
    if (props.range) {
      const value = (props.modelValue || {}) as { from?: string; to?: string }
      return [value.from ? parseYmd(value.from) : null, value.to ? parseYmd(value.to) : null].filter((item): item is Date => Boolean(item))
    }
    if (!props.modelValue || typeof props.modelValue !== 'string') return null
    const date = new Date(props.modelValue)
    return Number.isNaN(date.getTime()) ? null : date
  },
  set(value: Date | Date[] | null) {
    if (props.range) {
      const list = Array.isArray(value) ? value : []
      emit('update:modelValue', { from: list[0] ? ymd(list[0]) : '', to: list[1] ? ymd(list[1]) : '' })
      return
    }
    emit('update:modelValue', value instanceof Date ? value.toISOString() : '')
  },
})
</script>
