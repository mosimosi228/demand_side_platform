<template>
  <section class="grid w-full gap-3">
    <div class="flex flex-wrap items-center gap-2">
      <button type="button" class="btn btn-ghost px-3 py-1.5" @click="emit('update:modelValue', setAll(true))">Выбрать все</button>
      <button type="button" class="btn btn-ghost px-3 py-1.5" @click="emit('update:modelValue', setAll(false))">Снять все</button>
      <p class="text-sm text-white/55">{{ countOn(modelValue) }} ч</p>
    </div>
    <div class="overflow-x-auto">
      <div
        class="week-grid"
        @pointerdown="startPaint"
        @pointermove="movePaint"
        @pointerup="stopPaint"
        @pointercancel="stopPaint"
      >
        <div></div>
        <button
          v-for="hour in 24"
          :key="hour"
          type="button"
          class="week-hour"
          :title="range(hour - 1)"
          @click="emit('update:modelValue', toggleHour(modelValue, hour - 1))"
        >
          <span>{{ clock(hour - 1) }}</span>
        </button>
        <template v-for="(day, dayIndex) in days" :key="day">
          <button type="button" class="week-head" @click="emit('update:modelValue', toggleDay(modelValue, dayIndex))">
            {{ day }}
          </button>
          <button
            v-for="hour in 24"
            :key="`${day}-${hour}`"
            type="button"
            class="week-cell"
            :class="on(dayIndex, hour - 1) ? 'week-cell-on' : 'week-cell-off'"
            :data-index="dayIndex * 24 + (hour - 1)"
            :aria-pressed="on(dayIndex, hour - 1)"
            :aria-label="`${day} ${range(hour - 1)}`"
          ></button>
        </template>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-3 text-xs text-white/55">
      <span class="inline-flex items-center gap-1.5"><i class="week-cell week-cell-on"></i> Показывать</span>
      <span class="inline-flex items-center gap-1.5"><i class="week-cell week-cell-off"></i> Не показывать</span>
      <span v-if="timezone">{{ timezone }}</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import { countOn, paintCell, setAll, toggleDay, toggleHour } from '@/campaign/weekHours'

const props = defineProps<{ modelValue: string; timezone?: string }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()

const days = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']

function clock(hour: number) {
  return `${String(hour).padStart(2, '0')}:00`
}

function range(hour: number) {
  const to = hour === 23 ? '00' : String(hour + 1).padStart(2, '0')
  return `${clock(hour)}–${to}:00`
}

function on(day: number, hour: number) {
  return props.modelValue[(day * 24) + hour] === '1'
}

const painting = ref(false)
const paintOn = ref(true)

function indexAt(target: EventTarget | null): number | null {
  const node = target instanceof Element ? target.closest('[data-index]') : null
  if (!node) return null
  const index = Number((node as HTMLElement).dataset.index)
  return Number.isInteger(index) ? index : null
}

function indexFromPoint(x: number, y: number): number | null {
  const hit = document.elementFromPoint(x, y)
  return indexAt(hit)
}

function applyPaint(index: number) {
  if ((props.modelValue[index] === '1') === paintOn.value) return
  emit('update:modelValue', paintCell(props.modelValue, index, paintOn.value))
}

function startPaint(event: PointerEvent) {
  if (event.button !== 0) return
  const index = indexAt(event.target)
  if (index == null) return
  event.preventDefault()
  painting.value = true
  paintOn.value = props.modelValue[index] !== '1'
  applyPaint(index)
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
}

function movePaint(event: PointerEvent) {
  if (!painting.value) return
  const index = indexFromPoint(event.clientX, event.clientY)
  if (index == null) return
  applyPaint(index)
}

function stopPaint() {
  painting.value = false
}

onUnmounted(stopPaint)
</script>

<style>
.week-grid {
  display: grid;
  grid-template-columns: 1.7rem repeat(24, 1.7rem);
  gap: 2px;
  width: max-content;
  user-select: none;
  touch-action: none;
}
.week-head,
.week-hour,
.week-cell {
  border: 0;
  padding: 0;
}
.week-head,
.week-hour {
  background: transparent;
  color: var(--color-fg);
  font-size: 11px;
  line-height: 1;
  opacity: 0.7;
  cursor: pointer;
}
.week-head {
  height: 1.45rem;
}
.week-hour {
  position: relative;
  height: 2.35rem;
}
.week-hour span {
  position: absolute;
  left: 0.1rem;
  bottom: 0;
  transform: rotate(-36deg);
  transform-origin: left bottom;
  white-space: nowrap;
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}
.week-head {
  text-align: left;
}
.week-cell {
  width: 1.7rem;
  height: 1.45rem;
  border-radius: 3px;
  cursor: pointer;
}
.week-cell-on {
  background: var(--color-primary);
}
.week-cell-off {
  background: color-mix(in oklab, var(--color-fg) 12%, transparent);
}
</style>
