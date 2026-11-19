<template>
  <div>
    <PageHeader v-if="auction" :kicker="FORMAT_LABEL[auction.format]" :title="titleOf(auction.title)" :subtitle="auction.id">
      <StatusPill :status="auction.status" />
      <button v-if="canDelete" class="btn btn-danger" @click="remove">Удалить</button>
    </PageHeader>
    <p v-else-if="loading" class="text-sm text-white/45">Загрузка…</p>
    <EmptyNote v-else-if="error">{{ error }}</EmptyNote>
    <EmptyNote v-else>Аукцион не найден. В API нет чтения по id, список его не содержит.</EmptyNote>

    <template v-if="auction">
      <section class="card mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <Meta label="Тип" :value="TYPE_LABEL[auction.type]" />
        <Meta label="Оплата" :value="PAYMENT_LABEL[auction.payment_model]" />
        <Meta label="Минимальная ставка" :value="`${auction.floor_price}${auction.is_fixed_price ? ' · фикс' : ''}`" />
        <Meta label="Частота" :value="`${auction.rate_limit} / ${auction.rate_window}с`" />
        <Meta label="Категории" :value="categoryList(auction.categories)" />
        <Meta label="Создан" :value="when(auction.created_at)" />
      </section>

      <section class="mb-8">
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
        </DataTable>
      </section>

      <section v-if="auction.format === 'native'">
        <h2 class="mb-1 font-display text-xl">Коды нативных ассетов</h2>
        <p class="mb-3 max-w-2xl text-sm text-white/45">
          Коды меньше 500 общие и не удаляются. Код 500 и выше принадлежит этому аукциону.
        </p>
        <form class="card mb-3 grid items-end gap-3 sm:grid-cols-4" @submit.prevent="addType">
          <Field label="Код">
            <input v-model.number="typeForm.code" class="input" type="number" min="500" step="1" required />
          </Field>
          <Field label="Kind">
            <select v-model="typeForm.kind" class="input" required>
              <option v-for="kind in ASSET_KINDS" :key="kind" :value="kind">{{ kind }}</option>
            </select>
          </Field>
          <Field label="Имя">
            <input v-model="typeForm.name" class="input" required />
          </Field>
          <div class="flex items-end">
            <button class="btn btn-primary w-full" :disabled="busy">Добавить</button>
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
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { allowed } from '@/api/access'
import { api } from '@/api/client'
import { demand, findAuction } from '@/api/demand'
import type { Auction, Campaign, NativeAssetType, Person } from '@/api/types'
import { ASSET_KINDS, FORMAT_LABEL, PAYMENT_LABEL, STATUS_LABEL, STATUSES, TYPE_LABEL, categoryList, titleOf, when } from '@/catalog'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import EmptyNote from '@/components/EmptyNote.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import StatusPill from '@/components/StatusPill.vue'
import Meta from '@/components/Meta.vue'

const route = useRoute()
const router = useRouter()
const canDelete = computed(() => allowed('auction.delete'))
const toast = useToast()
const auction = ref<Auction | null>(null)
const loading = ref(true)
const error = ref('')
const busy = ref(false)
const people = ref<Person[]>([])
const seeAll = computed(() => allowed('campaign.see_all'))
const types = ref<NativeAssetType[]>([])
const table = ref<{ refresh: () => Promise<void> } | null>(null)
const typeForm = reactive({ code: 500, kind: 'title' as const, name: '' })

const id = computed(() => String(route.params.id))
const linkedParams = computed(() => ({ auction_id: auction.value?.id, format: auction.value?.format }))
const filters = computed<FilterConfig[]>(() => {
  const list: FilterConfig[] = [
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
]
const actions: Action<Campaign>[] = [
  { id: 'detach', label: 'Отвязать', class: 'btn-danger', handler: (item) => void detach(item.id) },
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
      seeAll.value ? demand.users.list().catch(() => [] as Person[]) : Promise.resolve([] as Person[]),
    ])
    people.value = userRows
    auction.value = found
    if (!auction.value) return
    if (auction.value.format === 'native') types.value = await demand.assetTypes.list(auction.value.id)
  } catch {
    error.value = 'Не удалось загрузить аукцион.'
    auction.value = null
  } finally {
    loading.value = false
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

onMounted(load)
</script>
