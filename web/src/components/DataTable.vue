<template>
  <div class="flex flex-col gap-4">
    <div v-if="!lite" class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
      <div class="flex flex-wrap items-stretch gap-2">
        <button v-if="filtersConfig?.length" type="button" class="btn btn-primary py-2 text-xs" @click="openFilters">
          <FunnelIcon class="h-4 w-4" />
          {{ t('table.filters') }}
          <span v-if="activeFilterCount" class="badge bg-white/15 text-white">{{ activeFilterCount }}</span>
        </button>
        <button type="button" class="btn btn-ghost py-2 text-xs" @click="openColumns">
          <ViewColumnsIcon class="h-4 w-4" />
          {{ t('table.columns') }}
          <span
            v-if="enabledColumnKeys.length && enabledColumnKeys.length < columns.length"
            class="badge bg-white/10 text-white/70"
          >{{ enabledColumnKeys.length }}/{{ columns.length }}</span>
        </button>
        <button v-if="activeFilterCount" type="button" class="btn btn-danger py-2 text-xs" @click="resetFilters">
          <XMarkIcon class="h-4 w-4" />
          {{ t('table.resetFilters') }}
        </button>
      </div>
      <div class="flex flex-wrap items-stretch gap-2 md:ml-auto">
        <div v-if="!hidePagination" class="dt-control">
          <span>{{ t('table.limit') }}</span>
          <input v-model.number="limit" type="number" min="1" max="100" />
        </div>
        <button type="button" class="btn btn-primary py-2 text-xs" :disabled="spinning" @click="refresh">
          <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': spinning }" />
          {{ t('table.refresh') }}
        </button>
      </div>
    </div>

    <div class="overflow-x-auto rounded-2xl border border-white/8 bg-[#12102a]/80">
      <p v-if="spinning" class="px-4 py-8 text-sm text-white/45">{{ t('common.loading') }}</p>
      <p v-else-if="loadError" class="px-4 py-8 text-sm text-red-300">{{ loadError }}</p>
      <p v-else-if="!displayItems.length" class="px-4 py-8 text-sm text-white/40">{{ emptyText || t('table.noResult') }}</p>
      <div v-else class="data-grid">
        <div
          v-for="row in gridRows"
          :key="row.key"
          class="data-row"
          :class="row.mode === 'head' ? 'data-head' : rowClickable ? 'cursor-pointer' : ''"
          @click="row.mode === 'row' && onRowClick($event, row.item)"
        >
          <div
            v-for="col in visibleColumns"
            :key="col.key"
            :data-label="row.mode === 'row' ? col.header : undefined"
            :class="row.mode === 'head' ? ['data-th', col.sortable === false ? '' : 'cursor-pointer', col.headerClass, dragOverKey === col.key ? 'bg-white/10' : ''] : ['data-td', col.class]"
            @click.stop="row.mode === 'head' && toggleSort(col)"
            @dragover.prevent="row.mode === 'head' && (dragOverKey = col.key)"
            @dragleave="row.mode === 'head' && dragOverKey === col.key && (dragOverKey = '')"
            @drop.prevent="row.mode === 'head' && onHeaderDrop(col.key, $event)"
          >
            <slot v-if="row.mode === 'row'" :name="col.key" :item="row.item">{{ cellValue(row.item, col.key) }}</slot>
            <span v-else class="inline-flex items-center gap-1.5">
              <button
                type="button"
                class="cursor-grab text-white/30 hover:text-white/70"
                draggable="true"
                aria-label="Перетащить колонку"
                @click.stop
                @dragstart="onHeaderDragStart(col.key, $event)"
                @dragend="dragOverKey = ''"
              >⋮⋮</button>
              {{ headerText(col) }}
            </span>
          </div>
          <div
            v-if="hasActionColumn"
            class="data-td flex justify-end gap-2 text-right"
            :class="{ 'data-th': row.mode === 'head' }"
            @click.stop
          >
            <button
              v-for="(act, i) in row.mode === 'row' ? visibleActions(row.item) : []"
              :key="act.id || String(i)"
              type="button"
              class="btn"
              :class="[actionClass(act, row.item), actionIcon(act, row.item) || actionGlyph(act, row.item) ? 'btn-icon' : 'py-1 text-xs']"
              :title="actionLabel(act, row.item)"
              :aria-label="actionLabel(act, row.item)"
              :disabled="actionDisabled(act, row.item)"
              @click="act.handler(row.item)"
            >
              <component :is="actionIcon(act, row.item)" v-if="actionIcon(act, row.item)" class="h-4 w-4" aria-hidden="true" />
              <svg
                v-else-if="actionGlyph(act, row.item)"
                class="h-4 w-4"
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
                stroke-width="1.5"
                stroke="currentColor"
                aria-hidden="true"
              >
                <path stroke-linecap="round" stroke-linejoin="round" :d="actionGlyph(act, row.item)" />
              </svg>
              <span v-else>{{ actionLabel(act, row.item) }}</span>
            </button>
          </div>
        </div>
        <div v-if="pagingMode === 'more' && hasNextPage" class="flex justify-center border-t border-white/5 px-4 py-3">
          <button type="button" class="btn btn-ghost py-2 text-xs" :disabled="loadingMore" @click="loadNextPage">
            {{ loadingMore ? 'Загрузка…' : 'Загрузить ещё' }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="!lite && !hidePagination && total > 0" class="flex flex-wrap items-center justify-between gap-3 text-sm text-white/50">
      <p v-if="pagingMode === 'more'">Показано {{ displayItems.length }} из {{ total }}</p>
      <p v-else>{{ t('table.total') }}: {{ total }} · {{ t('table.pageOf', { page, total: pageCount }) }}</p>
      <div class="flex items-center gap-1">
        <button type="button" class="btn py-1.5 text-xs" :class="pagingMode === 'pages' ? 'btn-primary' : 'btn-ghost'" @click="setPagingMode('pages')">Страницы</button>
        <button type="button" class="btn py-1.5 text-xs" :class="pagingMode === 'more' ? 'btn-primary' : 'btn-ghost'" @click="setPagingMode('more')">Лента</button>
      </div>
      <div class="flex items-center gap-1">
        <button v-if="pagingMode === 'pages'" type="button" class="btn btn-ghost py-1.5 text-xs" :disabled="page <= 1" @click="goPage(1)">
          <ChevronDoubleLeftIcon class="h-4 w-4" />
        </button>
        <button v-if="pagingMode === 'pages'" type="button" class="btn btn-ghost py-1.5 text-xs" :disabled="page <= 1" @click="goPage(page - 1)">
          <ChevronLeftIcon class="h-4 w-4" />
        </button>
        <button v-if="pagingMode === 'pages'" type="button" class="btn btn-ghost py-1.5 text-xs" :disabled="page >= pageCount" @click="goPage(page + 1)">
          <ChevronRightIcon class="h-4 w-4" />
        </button>
        <button v-if="pagingMode === 'pages'" type="button" class="btn btn-ghost py-1.5 text-xs" :disabled="page >= pageCount" @click="goPage(pageCount)">
          <ChevronDoubleRightIcon class="h-4 w-4" />
        </button>
      </div>
    </div>

    <div v-if="filtersModalOpen" class="dt-modal" @click.self="filtersModalOpen = false">
      <div class="card w-full max-w-2xl space-y-4">
        <div>
          <h3 class="font-semibold">{{ t('table.chooseFilters') }}</h3>
          <p class="mt-1 text-xs text-white/45">{{ t('table.chooseFiltersHint') }}</p>
        </div>
        <div class="space-y-3">
          <div v-for="filter in filtersConfig" :key="filter.key" class="rounded-xl border border-white/8 bg-[#0d0a1c] p-3">
            <label class="flex items-center gap-2 text-sm">
              <input
                v-if="!filter.required"
                type="checkbox"
                class="chk"
                :checked="modalSelectedKeys.includes(filter.key)"
                @change="toggleFilterKey(filter.key, ($event.target as HTMLInputElement).checked)"
              />
              <span class="font-medium">{{ filter.label || filter.key }}</span>
              <span v-if="filter.required" class="badge badge-off">{{ t('table.required') }}</span>
            </label>
            <div v-if="filter.required || modalSelectedKeys.includes(filter.key)" class="mt-2">
              <input
                v-if="filter.type === 'text'"
                v-model="modalDraftFilters[filter.key]"
                class="input"
                type="text"
                :placeholder="filter.placeholder"
              />
              <DateField
                v-else-if="filter.type === 'date'"
                range
                inline
                :model-value="dateDraft(filter.key)"
                @update:model-value="(value) => (modalDraftFilters[filter.key] = value)"
              />
              <FieldMultiselect
                v-else
                :model-value="selectDraft(filter)"
                :options="selectOptions(filter)"
                :multiple="filter.type === 'multiselect'"
                :allow-empty="true"
                :placeholder="filter.placeholder || t('table.selectPlaceholder')"
                @update:model-value="(v) => setSelectDraft(filter, v)"
              />
            </div>
          </div>
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-ghost" @click="filtersModalOpen = false">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary" @click="applyFilters">{{ t('table.apply') }}</button>
        </div>
      </div>
    </div>

    <div v-if="columnsModalOpen" class="dt-modal" @click.self="columnsModalOpen = false">
      <div class="card w-full max-w-md space-y-4">
        <div>
          <h3 class="font-semibold">{{ t('table.chooseColumns') }}</h3>
          <p class="mt-1 text-xs text-white/45">{{ t('table.chooseColumnsHint') }}</p>
        </div>
        <label v-for="col in columns" :key="col.key" class="flex items-center gap-2 text-sm">
          <input type="checkbox" class="chk" :checked="modalColumnKeys.includes(col.key)" @change="toggleColumn(col.key, ($event.target as HTMLInputElement).checked)" />
          {{ col.header }}
        </label>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-ghost" @click="columnsModalOpen = false">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary" @click="applyColumns">{{ t('table.apply') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch, type Component } from 'vue'
import type { AxiosInstance } from 'axios'
import DateField from '@/components/DateField.vue'
import FieldMultiselect, { type Opt } from '@/components/FieldMultiselect.vue'
import {
  ArrowPathIcon,
  ChevronDoubleLeftIcon,
  ChevronDoubleRightIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  FunnelIcon,
  ViewColumnsIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'

export type Column = {
  key: string
  header: string
  class?: string
  headerClass?: string
  sortable?: boolean
}

export type Action<T = any> = {
  id?: string
  label: string | ((item: T) => string)
  handler: (item: T) => void
  class?: string | ((item: T) => string)
  show?: (item: T) => boolean
  icon?: Component | ((item: T) => Component)
  disabled?: (item: T) => boolean
  loading?: (item: T) => boolean
}

export type FilterConfig = {
  key: string
  label?: string
  type: 'text' | 'select' | 'multiselect' | 'date'
  placeholder?: string
  options?: Opt[]
  url?: string
  client?: AxiosInstance
  defaultValue?: unknown
  required?: boolean
  loadedOptions?: Opt[]
  loadGroupBy?: string
  expandToQueryParams?: (value: unknown) => Record<string, string | undefined>
}

const props = withDefaults(
  defineProps<{
    client?: AxiosInstance
    dataUrl?: string
    columns: Column[]
    actions?: Action[]
    rowKey?: string
    filtersConfig?: FilterConfig[]
    extraParams?: Record<string, string | number | undefined>
    rows?: any[]
    loading?: boolean
    hidePagination?: boolean
    lite?: boolean
    emptyText?: string
    rowClickable?: boolean
    initialEnabledColumnKeys?: string[]
  }>(),
  { rowKey: 'id', filtersConfig: () => [], extraParams: () => ({}), rows: undefined, loading: false, hidePagination: false, lite: false, rowClickable: false },
)

const emit = defineEmits<{
  update: [{ items: any[]; total: number }]
  refresh: []
  'row-click': [any]
  'filters-changed': [Record<string, any>]
}>()

function t(key: string, params?: { page: number; total: number }) {
  if (key === 'table.pageOf' && params) return `${params.page} / ${params.total}`
  const text: Record<string, string> = {
    'table.filters': 'Фильтры',
    'table.columns': 'Колонки',
    'table.resetFilters': 'Сбросить',
    'table.limit': 'На странице',
    'table.refresh': 'Обновить',
    'common.loading': 'Загрузка…',
    'table.noResult': 'Ничего нет',
    'table.total': 'Всего',
    'table.chooseFilters': 'Фильтры',
    'table.chooseFiltersHint': 'Отметьте поля и задайте значения.',
    'table.required': 'обязательно',
    'table.selectPlaceholder': 'Выберите',
    'common.cancel': 'Отмена',
    'table.apply': 'Применить',
    'table.chooseColumns': 'Колонки',
    'table.chooseColumnsHint': 'Какие колонки показывать.',
  }
  return text[key] || key
}
const items = ref<any[]>([])
const remoteTotal = ref(0)
const page = ref(1)
const limit = ref(25)
const remoteLoading = ref(false)
const loadingMore = ref(false)
const pagingMode = ref<'pages' | 'more'>('more')
const dragOverKey = ref('')
const spinning = computed(() => (Boolean(props.loading) || remoteLoading.value) && !loadingMore.value)
const loadError = ref('')
const localFilters = ref<Record<string, any>>({})
const modalDraftFilters = ref<Record<string, any>>({})
const filtersModalOpen = ref(false)
const columnsModalOpen = ref(false)
const modalSelectedKeys = ref<string[]>([])
const enabledFilterKeys = ref<string[]>([])
const enabledColumnKeys = ref<string[]>([])
const modalColumnKeys = ref<string[]>([])
const loadedFilterOptions = ref<Record<string, Opt[]>>({})
const sortKey = ref('')
const sortAsc = ref(true)

const isLocal = computed(() => Array.isArray(props.rows))
const hasActionColumn = computed(() => Boolean(props.actions?.length))

const visibleColumns = computed(() => {
  const keys = enabledColumnKeys.value.length ? enabledColumnKeys.value : props.columns.map((c) => c.key)
  const byKey = new Map(props.columns.map((c) => [c.key, c]))
  return keys.map((key) => byKey.get(key)).filter((col): col is Column => Boolean(col))
})

const hasNextPage = computed(() => page.value * (limit.value || 1) < total.value)

const pageCount = computed(() => Math.max(1, Math.ceil(total.value / (limit.value || 1))))
const total = computed(() => (isLocal.value ? filteredLocal(props.rows || []).length : remoteTotal.value))

const activeFilterCount = computed(() =>
  enabledFilterKeys.value.filter((k) => {
    const f = props.filtersConfig?.find((x) => x.key === k)
    if (f?.required) return false
    const v = localFilters.value[k]
    if (v == null || v === '') return false
    if (Array.isArray(v) && !v.length) return false
    return true
  }).length,
)

const displayItems = computed(() => {
  if (isLocal.value) return sorted(paged(filteredLocal(props.rows || [])))
  return sorted(items.value)
})

const gridRows = computed(() => [
  { key: '__head__', mode: 'head' as const, item: undefined as any },
  ...displayItems.value.map((item) => ({ key: rowId(item) || String(item), mode: 'row' as const, item })),
])

function rowId(item: any) {
  const raw = item?.[props.rowKey] ?? item?.id ?? item?.group_key
  if (raw == null || raw === '') return ''
  if (typeof raw === 'object') {
    const s = typeof raw.toString === 'function' ? raw.toString() : ''
    if (s && s !== '[object Object]') return s
    return JSON.stringify(raw)
  }
  return String(raw)
}

function headerText(col: Column) {
  if (sortKey.value !== col.key) return col.header
  return `${col.header}${sortAsc.value ? ' ↑' : ' ↓'}`
}

function cellValue(item: any, key: string) {
  const v = item?.[key]
  if (v == null) return ''
  if (typeof v === 'object') return JSON.stringify(v)
  return v
}

function filteredLocal(list: any[]) {
  return list.filter((item) => {
    for (const f of props.filtersConfig || []) {
      if (!enabledFilterKeys.value.includes(f.key) && !f.required) continue
      const v = localFilters.value[f.key]
      if (v == null || v === '' || (Array.isArray(v) && !v.length)) continue
      const raw = String(item?.[f.key] ?? '')
      if (f.type === 'text') {
        if (!raw.toLowerCase().includes(String(v).toLowerCase())) return false
      } else if (f.type === 'select' || f.type === 'multiselect') {
        const wanted = Array.isArray(v)
          ? v.map((x: any) => (typeof x === 'object' && x && 'value' in x ? String(x.value) : String(x))).filter(Boolean)
          : [serialize(v)].filter(Boolean)
        if (wanted.length && !wanted.includes(raw)) return false
      }
    }
    return true
  })
}

function paged(list: any[]) {
  if (props.hidePagination) return list
  if (pagingMode.value === 'more') return list.slice(0, page.value * limit.value)
  const start = (page.value - 1) * limit.value
  return list.slice(start, start + limit.value)
}

function sorted(list: any[]) {
  if (!sortKey.value) return list
  const key = sortKey.value
  const dir = sortAsc.value ? 1 : -1
  return [...list].sort((a, b) => {
    const av = a?.[key]
    const bv = b?.[key]
    if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * dir
    return String(av ?? '').localeCompare(String(bv ?? ''), undefined, { numeric: true }) * dir
  })
}

function onHeaderDragStart(key: string, event: DragEvent) {
  event.dataTransfer?.setData('text/plain', key)
  if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move'
}

function onHeaderDrop(target: string, event: DragEvent) {
  const source = event.dataTransfer?.getData('text/plain') || ''
  dragOverKey.value = ''
  if (!source || source === target) return
  const order = enabledColumnKeys.value.length ? [...enabledColumnKeys.value] : props.columns.map((c) => c.key)
  const from = order.indexOf(source)
  const to = order.indexOf(target)
  if (from < 0 || to < 0) return
  const [moved] = order.splice(from, 1)
  order.splice(to, 0, moved)
  enabledColumnKeys.value = order
}

function toggleSort(col: Column) {
  if (col.sortable === false) return
  if (sortKey.value === col.key) sortAsc.value = !sortAsc.value
  else {
    sortKey.value = col.key
    sortAsc.value = true
  }
}

function onRowClick(ev: MouseEvent, item: any) {
  if (!props.rowClickable) return
  const el = ev.target as HTMLElement
  if (el.closest('a, button, input, textarea, select, label')) return
  emit('row-click', item)
}

function requiredKeys() {
  return (props.filtersConfig || []).filter((f) => f.required).map((f) => f.key)
}

function initFilters() {
  const next: Record<string, any> = {}
  for (const f of props.filtersConfig || []) {
    if (f.defaultValue !== undefined) next[f.key] = cloneVal(f.defaultValue)
    else if (f.type === 'date') next[f.key] = { from: '', to: '' }
    else next[f.key] = f.type === 'multiselect' ? [] : ''
  }
  localFilters.value = next
  enabledFilterKeys.value = [
    ...new Set([
      ...requiredKeys(),
      ...(props.filtersConfig || [])
        .filter((f) => hasFilterValue(next[f.key]))
        .map((f) => f.key),
    ]),
  ]
}

function hasFilterValue(v: unknown) {
  if (v == null || v === '') return false
  if (Array.isArray(v) && !v.length) return false
  if (v && typeof v === 'object' && 'from' in (v as object)) {
    const d = v as { from?: string; to?: string }
    return Boolean(d.from || d.to)
  }
  return true
}

function visibleActions(item: any) {
  return (props.actions || []).filter((a) => !a.show || a.show(item))
}

function actionLabel(act: Action, item: any) {
  return typeof act.label === 'function' ? act.label(item) : act.label
}

const GLYPH: Record<string, string> = {
  edit: 'm16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10',
  delete:
    'm14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 0 1-2.244 2.077H8.084a2.25 2.25 0 0 1-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 0 0-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 0 1 3.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 0 0-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 0 0-7.5 0',
  pause: 'M15.75 5.25v13.5m-7.5-13.5v13.5',
  play: 'M5.25 5.653c0-.856.917-1.398 1.667-.986l11.54 6.347a1.125 1.125 0 0 1 0 1.972l-11.54 6.347a1.125 1.125 0 0 1-1.667-.986V5.653Z',
  activate: 'M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
  deactivate: 'M15.75 5.25v13.5m-7.5-13.5v13.5',
  block: 'M18.364 18.364A9 9 0 0 0 5.636 5.636m12.728 12.728A9 9 0 0 1 5.636 5.636m12.728 12.728L5.636 5.636',
  detach: 'M13.181 8.68a4.503 4.503 0 0 1 1.903 6.405m-9.768-2.782L3.56 14.06a4.5 4.5 0 0 0 6.364 6.365l3.129-3.129m5.614-5.615 1.757-1.757a4.5 4.5 0 0 0-6.364-6.365l-4.5 4.5c-.258.26-.479.541-.661.84m1.903 6.405a4.495 4.495 0 0 1-1.242-.88 4.483 4.483 0 0 1-1.062-1.683m6.587 2.345 5.907 5.907m-5.907-5.907L8.898 8.898M2.991 2.99 8.898 8.9',
}

function actionIcon(act: Action, item: any) {
  if (!act.icon) return null
  return typeof act.icon === 'function' ? (act.icon as (i: any) => Component)(item) : act.icon
}

function actionGlyph(act: Action, item: any) {
  if (act.id === 'toggle') return item?.status === 'active' ? GLYPH.pause : GLYPH.play
  if (act.id && GLYPH[act.id]) return GLYPH[act.id]
  return ''
}

function actionClass(act: Action, item: any) {
  const c = typeof act.class === 'function' ? act.class(item) : act.class
  return c || 'btn-ghost'
}

function actionDisabled(act: Action, item: any) {
  return Boolean(act.disabled?.(item))
}

function actionLoading(act: Action, item: any) {
  return Boolean(act.loading?.(item))
}

function cloneVal(v: unknown) {
  if (Array.isArray(v)) return [...v]
  if (v && typeof v === 'object') return { ...(v as object) }
  return v
}

async function openFilters() {
  modalDraftFilters.value = JSON.parse(JSON.stringify(localFilters.value || {}))
  modalSelectedKeys.value = [...enabledFilterKeys.value]
  filtersModalOpen.value = true
  await loadGroupOptions()
}

function openColumns() {
  modalColumnKeys.value = enabledColumnKeys.value.length ? [...enabledColumnKeys.value] : props.columns.map((c) => c.key)
  columnsModalOpen.value = true
}

function toggleFilterKey(key: string, on: boolean) {
  const set = new Set(modalSelectedKeys.value)
  if (on) set.add(key)
  else set.delete(key)
  modalSelectedKeys.value = [...set]
}

function toggleColumn(key: string, on: boolean) {
  const set = new Set(modalColumnKeys.value)
  if (on) set.add(key)
  else set.delete(key)
  modalColumnKeys.value = [...set]
}

function dateDraft(key: string) {
  const cur = modalDraftFilters.value[key]
  if (!cur || typeof cur !== 'object' || Array.isArray(cur)) {
    modalDraftFilters.value[key] = { from: '', to: '' }
  }
  return modalDraftFilters.value[key] as { from: string; to: string }
}

function selectDraft(filter: FilterConfig) {
  const v = modalDraftFilters.value[filter.key]
  if (filter.type === 'multiselect') {
    if (Array.isArray(v)) return v.map((x: any) => (typeof x === 'object' && x?.value != null ? String(x.value) : String(x)))
    return []
  }
  if (v && typeof v === 'object' && 'value' in v) return String((v as Opt).value)
  return v == null ? '' : String(v)
}

function setSelectDraft(filter: FilterConfig, v: string | string[]) {
  modalDraftFilters.value[filter.key] = v
}

function selectOptions(filter: FilterConfig): Opt[] {
  return loadedFilterOptions.value[filter.key] || filter.loadedOptions || filter.options || []
}

function applyFilters() {
  localFilters.value = JSON.parse(JSON.stringify(modalDraftFilters.value))
  enabledFilterKeys.value = [...new Set([...requiredKeys(), ...modalSelectedKeys.value])]
  filtersModalOpen.value = false
  page.value = 1
  emit('filters-changed', { ...localFilters.value })
  void fetchData()
}

function applyColumns() {
  enabledColumnKeys.value = modalColumnKeys.value.length ? [...modalColumnKeys.value] : props.columns.map((c) => c.key)
  columnsModalOpen.value = false
}

async function resetFilters() {
  initFilters()
  page.value = 1
  emit('filters-changed', { ...localFilters.value })
  await fetchData()
}

function serialize(v: unknown): string {
  if (v == null) return ''
  if (Array.isArray(v)) {
    return v
      .map((x) => (x && typeof x === 'object' && 'value' in x ? String((x as Opt).value) : String(x)))
      .filter(Boolean)
      .join(',')
  }
  if (typeof v === 'object' && v && 'value' in v) return String((v as Opt).value)
  return String(v)
}

function buildParams() {
  const params = new URLSearchParams()
  params.set('page', String(page.value))
  params.set('limit', String(limit.value))
  const active = enabledFilterKeys.value
  for (const [k, v] of Object.entries(localFilters.value)) {
    const filter = (props.filtersConfig || []).find((f) => f.key === k)
    if (filter && active.length && !active.includes(k) && !filter.required) continue
    if (v == null || v === '') continue
    if (Array.isArray(v) && !v.length) continue
    if (filter?.expandToQueryParams) {
      const expanded = filter.expandToQueryParams(v)
      for (const [qk, qv] of Object.entries(expanded)) {
        if (qv) params.set(qk, qv)
      }
      continue
    }
    if (filter?.type === 'date' && v && typeof v === 'object' && 'from' in (v as object)) {
      const d = v as { from?: string; to?: string }
      if (d.from) params.set('from', d.from)
      if (d.to) params.set('to', d.to)
      continue
    }
    const s = serialize(v)
    if (s) params.set(k, s)
  }
  for (const [k, v] of Object.entries(props.extraParams || {})) {
    if (v == null || v === '') continue
    params.set(k, String(v))
  }
  return params
}

async function fetchData(opts?: { append?: boolean }) {
  const append = opts?.append === true && pagingMode.value === 'more'
  loadError.value = ''
  if (isLocal.value) {
    emit('update', { items: props.rows || [], total: total.value })
    return
  }
  if (!props.client || !props.dataUrl) return
  if (append) loadingMore.value = true
  else remoteLoading.value = true
  try {
    const { data } = await props.client.get(`${props.dataUrl}?${buildParams()}`)
    const next = data?.lists ?? data?.items ?? data ?? []
    const list = Array.isArray(next) ? next : []
    items.value = append ? [...items.value, ...list] : list
    remoteTotal.value = Number(data?.total ?? data?.total_count ?? items.value.length)
    emit('update', { items: items.value, total: remoteTotal.value })
  } catch (e: any) {
    if (append) page.value = Math.max(1, page.value - 1)
    else {
      items.value = []
      remoteTotal.value = 0
      loadError.value = e?.response?.data?.error || e?.message || t('table.noResult')
      emit('update', { items: [], total: 0 })
    }
  } finally {
    remoteLoading.value = false
    loadingMore.value = false
  }
}

async function loadNextPage() {
  if (pagingMode.value !== 'more' || props.hidePagination) return
  if (remoteLoading.value || loadingMore.value || !hasNextPage.value) return
  page.value += 1
  if (isLocal.value) return
  await fetchData({ append: true })
}

function setPagingMode(mode: 'pages' | 'more') {
  if (pagingMode.value === mode) return
  pagingMode.value = mode
  page.value = 1
  void fetchData()
}

function goPage(next: number) {
  page.value = next
  if (!isLocal.value && pagingMode.value === 'pages') void fetchData()
}

async function refresh() {
  page.value = 1
  if (isLocal.value) {
    emit('refresh')
    return
  }
  await fetchData()
}

async function loadGroupOptions() {
  const client = props.client
  if (!client || !props.dataUrl) return
  const paramsBase = new URLSearchParams()
  for (const [k, v] of Object.entries(props.extraParams || {})) {
    if (v == null || v === '') continue
    paramsBase.set(k, String(v))
  }
  for (const f of props.filtersConfig || []) {
    if (f.type !== 'date') continue
    const d = (modalDraftFilters.value[f.key] || localFilters.value[f.key]) as { from?: string; to?: string } | undefined
    if (d?.from) paramsBase.set('from', d.from)
    if (d?.to) paramsBase.set('to', d.to)
  }
  const next: Record<string, Opt[]> = { ...loadedFilterOptions.value }
  await Promise.all(
    (props.filtersConfig || []).map(async (filter) => {
      if (!filter.loadGroupBy) return
      if ((filter.options || []).length) return
      const params = new URLSearchParams(paramsBase)
      params.set('group_by', filter.loadGroupBy)
      params.set('limit', '200')
      params.set('page', '1')
      try {
        const { data } = await client.get(`${props.dataUrl}?${params}`)
        next[filter.key] = (data?.items || [])
          .map((r: any) => String(r.group_key ?? '').trim())
          .filter(Boolean)
          .map((value: string) => ({ value, title: value }))
      } catch {
        next[filter.key] = next[filter.key] || []
      }
    }),
  )
  loadedFilterOptions.value = next
}

async function loadDynamicOptions() {
  await Promise.all(
    (props.filtersConfig || []).map(async (filter) => {
      if (!filter.url) return
      const client = filter.client || props.client
      if (!client) return
      try {
        const { data } = await client.get(filter.url)
        filter.loadedOptions = data?.items ?? data ?? []
      } catch {
        filter.loadedOptions = []
      }
    }),
  )
}

watch(limit, () => {
  page.value = 1
  if (!isLocal.value) void fetchData()
})

watch(
  () => props.dataUrl,
  () => {
    page.value = 1
    void fetchData()
  },
)

watch(
  () => JSON.stringify(props.extraParams || {}),
  () => {
    loadedFilterOptions.value = {}
    page.value = 1
    void fetchData()
  },
)

onMounted(async () => {
  enabledColumnKeys.value = props.initialEnabledColumnKeys?.length
    ? [...props.initialEnabledColumnKeys]
    : props.columns.map((c) => c.key)
  initFilters()
  await loadDynamicOptions()
  await fetchData()
})

defineExpose({ refresh, fetchData })
</script>
