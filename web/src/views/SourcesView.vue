<template>
  <div>
    <PageHeader
      title="Источники"
      subtitle="Кто прислал запрос на показ."
    >
      <button v-if="canCreate" type="button" class="btn btn-primary" @click="openCreate">Новый источник</button>
    </PageHeader>

    <DataTable
      :rows="sources"
      :loading="loading"
      :columns="columns"
      :actions="actions"
      :filters-config="filters"
      row-key="id"
      :row-clickable="canUpdate"
      empty-text="Источников пока нет"
      @refresh="load"
      @row-click="openEdit"
    >
      <template #source_id="{ item }">
        <span class="font-mono text-sm font-medium text-white">{{ (item as Source).source_id }}</span>
        <p class="mt-0.5 font-mono text-[11px] text-white/35">{{ (item as Source).id }}</p>
      </template>
      <template #name="{ item }">
        <span :class="(item as Source).name ? 'text-white/90' : 'text-white/35'">
          {{ (item as Source).name || '—' }}
        </span>
      </template>
      <template #status="{ item }">
        <StatusPill :status="(item as Source).status" />
      </template>
      <template #created_at="{ item }">
        <span class="text-xs text-white/55">{{ formatDate((item as Source).created_at) }}</span>
      </template>
      <template #updated_at="{ item }">
        <span class="text-xs text-white/55">{{ formatDate((item as Source).updated_at) }}</span>
      </template>
    </DataTable>

    <Teleport to="body">
      <div
        v-if="modalOpen"
        class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/70 p-4 sm:items-center"
        @click.self="closeModal"
      >
        <form
          class="card my-auto w-full max-w-lg space-y-4 border border-white/12 bg-[#12102a] shadow-2xl"
          @submit.prevent="submit"
        >
          <div class="flex items-center justify-between gap-3">
            <h2 class="font-display text-xl">{{ editingId ? 'Редактировать источник' : 'Новый источник' }}</h2>
            <button type="button" class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="closeModal">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <Field label="Идентификатор источника (source_id)" hint="Уникальный ключ из source.ext.id входящего запроса.">
            <input
              v-model.trim="form.source_id"
              class="input font-mono"
              type="text"
              maxlength="255"
              required
              placeholder="partner-1"
            />
          </Field>

          <Field label="Название" hint="Отображаемое имя источника (необязательно).">
            <input
              v-model.trim="form.name"
              class="input"
              type="text"
              maxlength="255"
              placeholder="Партнёрская сеть"
            />
          </Field>

          <Field label="Статус модерации" hint="Для прохождения вайтлиста кампании источник должен иметь статус «Активен».">
            <SelectField v-model="form.status" :options="statusFieldOptions" :allow-empty="false" />
          </Field>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="btn btn-ghost" :disabled="saving" @click="closeModal">Отмена</button>
            <button type="submit" class="btn btn-primary" :disabled="saving">
              {{ saving ? 'Сохранение…' : editingId ? 'Сохранить' : 'Создать' }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import { useToast } from 'vue-toast-notification'
import { allowed } from '@/api/access'
import { demand } from '@/api/demand'
import type { Source, Status } from '@/api/types'
import { STATUS_LABEL } from '@/catalog'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import SelectField from '@/components/SelectField.vue'
import StatusPill from '@/components/StatusPill.vue'

const SOURCE_STATUSES: Status[] = ['active', 'moderated', 'inactive', 'blocked']
const statusFieldOptions = SOURCE_STATUSES.map((status) => ({ value: status, title: STATUS_LABEL[status] || status }))

const toast = useToast()
const sources = ref<Source[]>([])
const loading = ref(false)
const saving = ref(false)
const modalOpen = ref(false)
const editingId = ref<string | null>(null)

const form = reactive<{ source_id: string; name: string; status: Status }>({
  source_id: '',
  name: '',
  status: 'moderated',
})

const canCreate = computed(() => allowed('source.create'))
const canUpdate = computed(() => allowed('source.update'))
const canDelete = computed(() => allowed('source.delete'))

const columns: Column[] = [
  { key: 'source_id', header: 'Источник' },
  { key: 'name', header: 'Название' },
  { key: 'status', header: 'Статус' },
  { key: 'created_at', header: 'Создан' },
  { key: 'updated_at', header: 'Обновлён' },
]

const filters: FilterConfig[] = [
  { key: 'source_id', type: 'text', label: 'Источник', placeholder: 'Часть source_id' },
  { key: 'name', type: 'text', label: 'Название', placeholder: 'Часть названия' },
  {
    key: 'status',
    type: 'select',
    label: 'Статус',
    options: [
      { value: '', title: 'Все' },
      ...SOURCE_STATUSES.map((status) => ({ value: status, title: STATUS_LABEL[status] || status })),
    ],
  },
]

const actions = computed<Action<Source>[]>(() => {
  const list: Action<Source>[] = []

  if (canUpdate.value) {
    list.push(
      {
        id: 'activate',
        label: 'Активировать',
        class: 'btn-ghost',
        show: (item: Source) => item.status !== 'active',
        handler: async (item: Source) => {
          await setStatus(item, 'active', 'Источник активирован')
        },
      },
      {
        id: 'deactivate',
        label: 'Выключить',
        class: 'btn-ghost',
        show: (item: Source) => item.status === 'active',
        handler: async (item: Source) => {
          await setStatus(item, 'inactive', 'Источник выключен')
        },
      },
      {
        id: 'block',
        label: 'Заблокировать',
        class: 'btn-ghost',
        show: (item: Source) => item.status !== 'blocked',
        handler: async (item: Source) => {
          await setStatus(item, 'blocked', 'Источник заблокирован')
        },
      },
      {
        id: 'edit',
        label: 'Редактировать',
        class: 'btn-ghost',
        handler: (item: Source) => {
          openEdit(item)
        },
      },
    )
  }

  if (canDelete.value) {
    list.push({
      id: 'delete',
      label: 'Удалить',
      class: 'btn-danger',
      handler: async (item: Source) => {
        if (!window.confirm(`Удалить источник «${item.source_id}»? Ссылки на него также будут удалены из списков кампаний.`)) return
        await demand.sources.remove(item.id)
        toast.success('Источник удалён', { position: 'top-right' })
        await load()
      },
    })
  }

  return list
})

async function load() {
  loading.value = true
  try {
    sources.value = await demand.sources.list()
  } finally {
    loading.value = false
  }
}

async function setStatus(item: Source, status: Status, message: string) {
  await demand.sources.update(item.id, {
    source_id: item.source_id,
    name: item.name || '',
    status,
  })
  toast.success(message, { position: 'top-right' })
  await load()
}

function openCreate() {
  if (!canCreate.value) return
  editingId.value = null
  form.source_id = ''
  form.name = ''
  form.status = 'active'
  modalOpen.value = true
}

function openEdit(item: Source) {
  if (!canUpdate.value) return
  editingId.value = item.id
  form.source_id = item.source_id
  form.name = item.name || ''
  form.status = SOURCE_STATUSES.includes(item.status) ? item.status : 'moderated'
  modalOpen.value = true
}

function closeModal() {
  if (saving.value) return
  modalOpen.value = false
}

async function submit() {
  if (!form.source_id.trim()) {
    toast.error('Укажите идентификатор источника', { position: 'top-right' })
    return
  }
  saving.value = true
  try {
    const payload = {
      source_id: form.source_id.trim(),
      name: form.name.trim(),
      status: form.status,
    }
    if (editingId.value) {
      await demand.sources.update(editingId.value, payload)
      toast.success('Источник обновлён', { position: 'top-right' })
    } else {
      await demand.sources.create(payload)
      toast.success('Источник создан', { position: 'top-right' })
    }
    modalOpen.value = false
    await load()
  } finally {
    saving.value = false
  }
}

function formatDate(raw?: string) {
  if (!raw) return '—'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString('ru-RU', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape' && modalOpen.value) closeModal()
}

onMounted(() => {
  window.addEventListener('keydown', onKeyDown)
  load()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeyDown)
})
</script>
