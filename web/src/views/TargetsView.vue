<template>
  <div>
    <PageHeader title="Таргеты" subtitle="Справочники значений таргетов." />

    <nav class="mb-5 flex flex-wrap gap-2">
      <button
        v-for="item in dictionaries"
        :key="item.id"
        type="button"
        class="btn py-2 text-xs"
        :class="dimension === item.id ? 'btn-primary' : 'btn-ghost'"
        @click="dimension = item.id"
      >
        {{ item.label }}
      </button>
    </nav>

    <DataTable
      ref="table"
      :key="dimension"
      :client="api"
      data-url="/target-dictionaries"
      :columns="columns"
      :filters-config="filters"
      :extra-params="{ dimension }"
      :actions="actions"
      row-key="id"
      row-clickable
      empty-text="Строк пока нет"
      @row-click="openEdit"
    >
      <template #name="{ item }">
        <span :class="labelOf(item) ? 'text-white/90' : 'text-white/35'">{{ labelOf(item) || '—' }}</span>
      </template>
      <template #status="{ item }">{{ statusLabel((item as TargetDictionaryRow).status) }}</template>
    </DataTable>

    <Teleport to="body">
      <div
        v-if="modalOpen"
        class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/70 p-4 sm:items-center"
        @click.self="closeModal"
      >
        <form class="card sheet-glass my-auto w-full max-w-lg space-y-4" @submit.prevent="submit">
          <div class="flex items-center justify-between gap-3">
            <h2 class="font-display text-xl">{{ modalTitle }}</h2>
            <button type="button" class="btn btn-ghost btn-icon" aria-label="Закрыть" :disabled="saving" @click="closeModal">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
          <div class="flex justify-end">
            <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? 'Сохранение…' : 'Сохранить' }}</button>
          </div>

          <Field v-if="editable" label="Код">
            <input :value="form.code" class="input font-mono" type="text" readonly />
          </Field>

          <Field v-if="editable" label="Подпись">
            <input v-model="form.name" class="input" type="text" />
          </Field>

          <Field label="Статус">
            <select v-model="form.status" class="input">
              <option value="active">Активен</option>
              <option value="inactive">Выключен</option>
              <option value="blocked">Заблокирован</option>
              <option value="moderated">На модерации</option>
            </select>
          </Field>

        </form>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { useToast } from 'vue-toast-notification'
import { api } from '@/api/client'
import { demand } from '@/api/demand'
import type { TargetDictionaryRow, TargetLists } from '@/api/types'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'

const dictionaries = [
  { id: 'country', label: 'Страна' },
  { id: 'isp', label: 'ISP' },
  { id: 'carrier', label: 'Оператор' },
  { id: 'os', label: 'ОС' },
  { id: 'os_version', label: 'Версия ОС' },
  { id: 'client', label: 'Браузер' },
  { id: 'client_version', label: 'Версия браузера' },
  { id: 'device_model', label: 'Модель' },
  { id: 'device_lang', label: 'Язык' },
] as const

type Dimension = (typeof dictionaries)[number]['id']

const toast = useToast()
const table = ref<{ refresh: () => Promise<void> } | null>(null)
const dimension = ref<Dimension>('country')
const modalOpen = ref(false)
const saving = ref(false)
const form = reactive({ id: 0, code: '', name: '', status: 'active' })

const editable = computed(() => dimension.value === 'country' || dimension.value === 'device_lang')
const current = computed(() => dictionaries.find((item) => item.id === dimension.value))
const modalTitle = computed(() => current.value?.label || 'Таргет')

const parents = ref<TargetLists | null>(null)

const filters = computed<FilterConfig[]>(() => {
  const search: FilterConfig = { key: 'q', type: 'text', label: 'Поиск', placeholder: 'Часть значения', required: true }
  const parent = parentFilter()
  return parent ? [search, parent] : [search]
})

function parentFilter(): FilterConfig | null {
  const dict = parents.value
  if (!dict) return null
  if (dimension.value === 'isp' || dimension.value === 'carrier') {
    return parentSelect('Страна', 'Все страны', dict.country)
  }
  if (dimension.value === 'os_version') {
    return parentSelect('ОС', 'Все ОС', dict.os)
  }
  if (dimension.value === 'client_version') {
    return parentSelect('Браузер', 'Все браузеры', dict.client)
  }
  return null
}

function parentSelect(label: string, all: string, rows: { id: number; name: string }[] | undefined): FilterConfig {
  return {
    key: 'parent',
    type: 'select',
    label,
    required: true,
    defaultValue: '',
    options: [{ value: '', title: all }, ...(rows || []).map((row) => ({ value: String(row.id), title: row.name }))],
  }
}

const statusColumn: Column = { key: 'status', header: 'Статус', sortable: false }

const columns = computed<Column[]>(() => {
  if (dimension.value === 'country' || dimension.value === 'device_lang') {
    return [
      { key: 'code', header: 'Код', sortable: false },
      { key: 'name', header: 'Подпись', sortable: false },
      statusColumn,
    ]
  }
  if (dimension.value === 'isp' || dimension.value === 'carrier') {
    return [
      { key: 'code', header: 'Страна', sortable: false },
      { key: 'name', header: current.value?.label || 'Значение', sortable: false },
      statusColumn,
    ]
  }
  if (dimension.value === 'client_version') {
    return [
      { key: 'browser', header: 'Браузер', sortable: false },
      { key: 'version', header: 'Версия', sortable: false },
      statusColumn,
    ]
  }
  if (dimension.value === 'os_version') {
    return [
      { key: 'os', header: 'ОС', sortable: false },
      { key: 'version', header: 'Версия', sortable: false },
      statusColumn,
    ]
  }
  return [{ key: 'name', header: current.value?.label || 'Значение', sortable: false }, statusColumn]
})

function statusLabel(status?: string) {
  if (status === 'inactive') return 'Выключен'
  if (status === 'blocked') return 'Заблокирован'
  if (status === 'moderated') return 'На модерации'
  return 'Активен'
}

function labelOf(item: TargetDictionaryRow) {
  return item.name || ''
}

function rowLabel(item: TargetDictionaryRow) {
  return item.name || item.version || item.code || String(item.id)
}

const actions = computed<Action<TargetDictionaryRow>[]>(() => [
  {
    id: 'delete',
    label: 'Удалить',
    class: 'btn-danger',
    handler: async (item) => {
      if (!window.confirm(`Удалить «${rowLabel(item)}»?`)) return
      await demand.targetDictionaries.remove(dimension.value, item.id)
      toast.success('Строка удалена', { position: 'top-right' })
      await table.value?.refresh()
    },
  },
])

function openEdit(item: TargetDictionaryRow) {
  form.id = item.id
  form.code = item.code || ''
  form.name = item.name || ''
  form.status = item.status || 'active'
  modalOpen.value = true
}

function closeModal() {
  if (saving.value) return
  modalOpen.value = false
}

async function submit() {
  saving.value = true
  try {
    await demand.targetDictionaries.update(dimension.value, form.id, {
      name: editable.value ? form.name.trim() : undefined,
      status: form.status,
    })
    toast.success('Подпись сохранена', { position: 'top-right' })
    modalOpen.value = false
    await table.value?.refresh()
  } finally {
    saving.value = false
  }
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && modalOpen.value) closeModal()
}

watch(dimension, () => {
  modalOpen.value = false
})

onMounted(async () => {
  window.addEventListener('keydown', onKeyDown)
  parents.value = await demand.targetLists.list().catch(() => null)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKeyDown))
</script>
