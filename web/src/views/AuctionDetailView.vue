<template>
  <div>
    <PageHeader v-if="auction" :kicker="FORMAT_LABEL[auction.format]" :title="titleOf(auction.title)" :subtitle="auction.id">
      <StatusPill :status="auction.status" />
      <button v-if="canDelete" class="btn btn-danger" @click="remove">Удалить</button>
    </PageHeader>
    <p v-else-if="loading" class="text-sm text-white/45">Загрузка…</p>
    <EmptyNote v-else-if="error">{{ error }}</EmptyNote>
    <EmptyNote v-else>Аукцион не найден.</EmptyNote>

    <template v-if="auction">
      <nav v-if="canUpdate && auctionTabs.length > 1" class="mb-5 flex flex-wrap gap-2">
        <button v-for="item in auctionTabs" :key="item.id" type="button" class="btn py-2 text-xs" :class="tab === item.id ? 'btn-primary' : 'btn-ghost'" @click="tab = item.id">
          {{ item.label }}
        </button>
      </nav>

      <form v-if="canUpdate && tab === 'general'" class="mb-6 grid gap-4" @submit.prevent="save">
        <div class="flex justify-end">
          <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : 'Сохранить' }}</button>
        </div>
        <div class="card grid gap-4">
        <Field label="Название">
          <input v-model="form.title" class="input" maxlength="255" :placeholder="titlePlaceholder" />
        </Field>
        <Field v-if="admin" label="external_id">
          <input v-model="form.external_id" class="input" maxlength="36" />
        </Field>
        <div class="grid items-end gap-4 sm:grid-cols-2">
          <Field label="Формат">
            <SelectField v-model="form.format" :options="formatOptions" :allow-empty="false" />
          </Field>
          <Field label="Тип">
            <SelectField v-model="form.type" :options="typeOptions" :allow-empty="false" />
          </Field>
          <Field label="Статус">
            <SelectField v-model="form.status" :options="statusFieldOptions" :allow-empty="false" />
          </Field>
          <Field label="Оплата">
            <SelectField v-model="form.payment_model" :options="paymentOptions" :allow-empty="false" />
          </Field>
          <Field label="Минимальная ставка">
            <input v-model.number="form.floor_price" class="input" type="number" min="0" step="0.0001" required />
          </Field>
          <Field label="Окно частоты, сек">
            <input v-model.number="form.rate_window" class="input" type="number" min="1" step="1" required />
          </Field>
          <Field label="Лимит в окне">
            <input v-model.number="form.rate_limit" class="input" type="number" min="0" step="1" required />
          </Field>
          <label class="flex items-end gap-2 pb-2 text-sm text-white/80">
            <input v-model="form.is_fixed_price" class="chk" type="checkbox" />
            Фиксированная ставка (CPM, $)
          </label>
          <label class="flex items-end gap-2 pb-2 text-sm text-white/80">
            <input v-model="form.is_private" class="chk" type="checkbox" />
            Приватный
          </label>
        </div>
        <Field label="Категории">
          <CategorySelect v-model="form.categories" />
        </Field>
        </div>
      </form>
      <section v-else-if="tab === 'general'" class="card mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Meta label="Тип" :value="TYPE_LABEL[auction.type]" />
        <Meta label="Оплата" :value="PAYMENT_LABEL[auction.payment_model]" />
        <Meta label="Категории" :value="categoryList(auction.categories)" />
      </section>

      <section v-if="tab === 'users'" class="space-y-4">
        <form class="card grid items-end gap-3 sm:grid-cols-3" @submit.prevent="addUser">
          <div class="sm:col-span-2">
            <Field label="Пользователь">
              <SelectField v-model="userForm.user_id" :options="userOptions" placeholder="Выберите человека" />
            </Field>
          </div>
          <button class="btn btn-primary" :disabled="busy || !userForm.user_id">Привязать</button>
        </form>
        <DataTable
          ref="usersTable"
          :key="auction.id"
          :client="api"
          :data-url="`/auctions/${auction.id}/users`"
          :columns="userColumns"
          :actions="userActions"
          row-key="user_id"
          empty-text="Никто не привязан."
        >
          <template #email="{ item }">{{ item.email || '—' }}</template>
          <template #username="{ item }">{{ item.username || '—' }}</template>
        </DataTable>
      </section>

      <section v-if="tab === 'general'" class="mb-8">
        <h2 class="mb-3 font-display text-xl">Кампании</h2>
        <DataTable
          ref="table"
          :client="api"
          data-url="/campaigns"
          :extra-params="linkedParams"
          :columns="columns"
          :actions="actions"
          :filters-config="filters"
          row-key="id"
          row-clickable
          empty-text="Связей нет."
          @row-click="open"
        >
          <template #title="{ item }">
            <router-link :to="`/campaigns/${item.id}`" class="font-medium text-white hover:text-pink-200">
              {{ titleOf(item.title) }}
            </router-link>
            <p class="mt-0.5 font-mono text-[11px] text-white/35">{{ item.id }}</p>
          </template>
          <template #status="{ item }"><StatusPill :status="item.status" /></template>
          <template #payment_model="{ item }">{{ PAYMENT_LABEL[item.payment_model as Campaign['payment_model']] }}</template>
          <template #created_at="{ item }">{{ when(item.created_at) }}</template>
        </DataTable>
      </section>

      <section v-if="tab === 'general' && auction.format === 'native'">
        <h2 class="mb-1 font-display text-xl">Коды нативных ассетов</h2>
        <p class="mb-3 max-w-2xl text-sm text-white/45">
          Коды меньше 500 общие и не удаляются. Код 500 и выше принадлежит этому аукциону.
        </p>
        <form class="card mb-3 grid items-end gap-3 sm:grid-cols-4" @submit.prevent="addType">
          <Field label="Код">
            <input v-model.number="typeForm.code" class="input" type="number" min="500" step="1" required />
          </Field>
          <Field label="Kind">
            <SelectField v-model="typeForm.kind" :options="kindOptions" :allow-empty="false" />
          </Field>
          <Field label="Имя">
            <input v-model="typeForm.name" class="input" required />
          </Field>
          <div class="flex items-end">
            <button class="btn btn-primary w-full" :disabled="busy">+ Добавить</button>
          </div>
        </form>
        <EmptyNote v-if="!types.length">Кодов нет.</EmptyNote>
        <div v-else class="card overflow-hidden p-0">
          <table class="w-full text-left text-sm">
            <thead class="text-[11px] uppercase tracking-wider text-white/40">
              <tr>
                <th class="px-4 py-3 font-semibold">Код</th>
                <th class="px-4 py-3 font-semibold">Kind</th>
                <th class="px-4 py-3 font-semibold">Имя</th>
                <th class="px-4 py-3 font-semibold">Область</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in types" :key="item.id" class="border-t border-white/5">
                <td class="px-4 py-3 font-mono">{{ item.code }}</td>
                <td class="px-4 py-3">{{ item.kind }}</td>
                <td class="px-4 py-3">{{ item.name }}</td>
                <td class="px-4 py-3 text-white/50">{{ item.auction_id ? 'этот аукцион' : 'общий IAB' }}</td>
                <td class="px-4 py-3 text-right">
                  <button v-if="item.auction_id" class="btn btn-danger py-1.5 text-xs" @click="removeType(item.id)">Удалить</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { allowed, isAdmin } from '@/api/access'
import { api } from '@/api/client'
import { demand, allPages, findAuction } from '@/api/demand'
import type { AssetKind, Auction, AuctionKind, AuctionUser, Campaign, Format, NativeAssetType, PaymentModel, Person, Status } from '@/api/types'
import { ASSET_KINDS, AUCTION_TYPES, FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, STATUS_LABEL, STATUSES, TYPE_LABEL, auctionDefaultTitle, categoryList, placeByCreated, titleOf, when } from '@/catalog'
import CategorySelect from '@/components/CategorySelect.vue'
import { createdSortFilter } from '@/components/createdSort'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import SelectField from '@/components/SelectField.vue'
import EmptyNote from '@/components/EmptyNote.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import StatusPill from '@/components/StatusPill.vue'
import Meta from '@/components/Meta.vue'

const route = useRoute()
const router = useRouter()
const canDelete = computed(() => allowed('auction.delete'))
const canUpdate = computed(() => allowed('auction.update'))
const admin = computed(() => isAdmin())
const formatOptions = FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))
const typeOptions = AUCTION_TYPES.map((item) => ({ value: item, title: TYPE_LABEL[item] }))
const statusFieldOptions = STATUSES.map((item) => ({ value: item, title: STATUS_LABEL[item] }))
const paymentOptions = PAYMENTS.map((item) => ({ value: item, title: PAYMENT_LABEL[item] }))
const kindOptions = ASSET_KINDS.map((kind) => ({ value: kind, title: kind }))
const form = reactive({
  title: '',
  external_id: '',
  format: 'display' as Format,
  type: 'oa' as AuctionKind,
  status: 'active' as Status,
  payment_model: 'per_show' as PaymentModel,
  floor_price: 0,
  is_fixed_price: false,
  rate_window: 60,
  rate_limit: 0,
  categories: [] as string[],
  is_private: false,
})
const tab = ref<'general' | 'users'>('general')
const userForm = reactive({ user_id: '' })
const usersTable = ref<{ refresh: () => Promise<void> } | null>(null)
const auctionTabs = computed(() => {
  const list: { id: 'general' | 'users'; label: string }[] = [{ id: 'general', label: 'Общее' }]
  if (canUpdate.value && auction.value?.is_private) list.push({ id: 'users', label: 'Пользователи' })
  return list
})
const toast = useToast()
const auction = ref<Auction | null>(null)
const siblings = ref<Auction[]>([])
const titlePlaceholder = computed(() => {
  const self = auction.value ? { id: auction.value.id, created_at: auction.value.created_at } : undefined
  return auctionDefaultTitle(form.format, placeByCreated(siblings.value, self))
})
const loading = ref(true)
const error = ref('')
const busy = ref(false)
const people = ref<Person[]>([])
const userOptions = computed(() => people.value.map((person) => ({ value: person.id, title: person.email || person.username })))
const seeAll = computed(() => allowed('campaign.see_all'))
const types = ref<NativeAssetType[]>([])
const table = ref<{ refresh: () => Promise<void> } | null>(null)
const typeForm = reactive({ code: 500, kind: 'title' as AssetKind, name: '' })

const id = computed(() => String(route.params.id))
const linkedParams = computed(() => ({ auction_id: auction.value?.id, format: auction.value?.format }))
const filters = computed<FilterConfig[]>(() => {
  const list: FilterConfig[] = [
    createdSortFilter(),
    { key: 'title', type: 'text', label: 'Название', placeholder: 'Часть названия' },
    { key: 'status', type: 'select', label: 'Статус', options: [{ value: '', title: 'Все' }, ...STATUSES.map((item) => ({ value: item, title: STATUS_LABEL[item] }))] },
  ]
  if (seeAll.value) {
    list.push({
      key: 'owner_id',
      type: 'select',
      label: 'Владелец',
      options: [{ value: '', title: 'Все' }, ...people.value.map((person) => ({ value: person.id, title: person.email || person.username }))],
    })
  }
  return list
})
const columns: Column[] = [
  { key: 'title', header: 'Название' },
  { key: 'status', header: 'Статус' },
  { key: 'payment_model', header: 'Оплата' },
  { key: 'created_at', header: 'Создан' },
]
const actions: Action<Campaign>[] = [
  { id: 'detach', label: 'Отвязать', class: 'btn-danger', handler: (item) => void detach(item.id) },
]
const userColumns: Column[] = [
  { key: 'email', header: 'Email' },
  { key: 'username', header: 'Имя' },
]
const userActions: Action<AuctionUser>[] = [
  {
    id: 'unlink',
    label: 'Отвязать',
    class: 'btn-danger',
    handler: (item) => void unlinkUser(item.user_id),
  },
]

function open(item: Campaign) {
  router.push(`/campaigns/${item.id}`)
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [found, userRows] = await Promise.all([
      findAuction(id.value),
      canUpdate.value || seeAll.value ? demand.users.list().catch(() => [] as Person[]) : Promise.resolve([] as Person[]),
    ])
    people.value = userRows
    auction.value = found
    if (!auction.value) return
    fillForm(auction.value)
    siblings.value = await allPages((page) => demand.auctions.list(page, 200))
    if (auction.value.format === 'native') types.value = await demand.assetTypes.list(auction.value.id)
  } catch {
    error.value = 'Не удалось загрузить аукцион.'
    auction.value = null
  } finally {
    loading.value = false
  }
}

function fillForm(row: Auction) {
  form.title = row.title || ''
  form.format = row.format
  form.type = row.type
  form.status = row.status
  form.payment_model = row.payment_model
  form.floor_price = row.floor_price
  form.is_fixed_price = row.is_fixed_price
  form.rate_window = row.rate_window
  form.rate_limit = row.rate_limit
  form.categories = [...(row.categories || [])]
  form.is_private = row.is_private
  form.external_id = row.external_id || ''
}

async function save() {
  if (!auction.value || !canUpdate.value) return
  busy.value = true
  try {
    const row = await demand.auctions.update(auction.value.id, {
      title: form.title.trim(),
      format: form.format,
      type: form.type,
      status: form.status,
      floor_price: form.floor_price,
      is_fixed_price: form.is_fixed_price,
      payment_model: form.payment_model,
      rate_window: form.rate_window,
      rate_limit: form.rate_limit,
      categories: form.categories,
      is_private: form.is_private,
      ...(admin.value ? { external_id: form.external_id.trim() } : {}),
    })
    auction.value = row
    fillForm(row)
    if (!row.is_private) tab.value = 'general'
    if (row.format === 'native') types.value = await demand.assetTypes.list(row.id)
    else types.value = []
    toast.success('Аукцион сохранён', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

async function detach(campaignId: string) {
  if (!auction.value || !window.confirm('Отвязать кампанию?')) return
  await demand.links.remove(auction.value.id, campaignId)
  await table.value?.refresh()
}

async function addType() {
  if (!auction.value) return
  busy.value = true
  try {
    await demand.assetTypes.create({
      auction_id: auction.value.id,
      code: typeForm.code,
      kind: typeForm.kind,
      name: typeForm.name.trim(),
    })
    typeForm.name = ''
    types.value = await demand.assetTypes.list(auction.value.id)
    toast.success('Код добавлен', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

async function removeType(typeId: string) {
  if (!auction.value || !window.confirm('Удалить код ассета?')) return
  await demand.assetTypes.remove(typeId)
  types.value = types.value.filter((item) => item.id !== typeId)
}

async function remove() {
  if (!auction.value || !window.confirm('Удалить аукцион?')) return
  await demand.auctions.remove(auction.value.id)
  router.push('/')
}

async function addUser() {
  if (!auction.value || !userForm.user_id) return
  busy.value = true
  try {
    await demand.auctions.addUser(auction.value.id, userForm.user_id)
    userForm.user_id = ''
    await usersTable.value?.refresh()
    toast.success('Пользователь привязан', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

async function unlinkUser(userId: string) {
  if (!auction.value || !window.confirm('Отвязать пользователя? Кампании и креативы на этом аукционе будут заблокированы.')) return
  await demand.auctions.removeUser(auction.value.id, userId)
  await usersTable.value?.refresh()
  toast.success('Пользователь отвязан', { position: 'top-right' })
}

watch(
  () => auction.value?.is_private,
  (value) => {
    if (!value && tab.value === 'users') tab.value = 'general'
  },
)

onMounted(load)
</script>
