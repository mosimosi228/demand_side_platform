<template>
  <div>
    <PageHeader title="Аукционы" subtitle="Слот инвентаря: кампании соревнуются за показ.">
      <router-link v-if="canCreate" to="/auctions/new" class="btn btn-primary">+ Новый аукцион</router-link>
    </PageHeader>
    <DataTable ref="table" :client="api" data-url="/auctions" :columns="columns" :actions="actions" :filters-config="filters" row-key="id">
      <template #title="{ item }">
        <router-link :to="`/auctions/${item.id}`" class="font-medium text-white hover:text-pink-200">
          {{ titleOf(item.title) }}
        </router-link>
        <p class="mt-0.5 font-mono text-[11px] text-white/35">{{ item.id }}</p>
      </template>
      <template #format="{ item }">{{ FORMAT_LABEL[(item as Auction).format] }}</template>
      <template #type="{ item }">{{ TYPE_LABEL[(item as Auction).type] }}</template>
      <template #status="{ item }"><StatusPill :status="(item as Auction).status" /></template>
      <template #floor_price="{ item }">{{ money((item as Auction).floor_price) }}{{ (item as Auction).is_fixed_price ? ' фикс' : '' }}</template>
      <template #payment_model="{ item }">{{ PAYMENT_LABEL[(item as Auction).payment_model] }}</template>
      <template #created_at="{ item }">{{ when((item as Auction).created_at) }}</template>
    </DataTable>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useToast } from 'vue-toast-notification'
import { api } from '@/api/client'
import type { Auction } from '@/api/types'
import { allowed } from '@/api/access'
import { auctionAskURL } from '@/api/auctionAsk'
import { demand } from '@/api/demand'
import { AUCTION_TYPES, FORMAT_LABEL, FORMATS, PAYMENT_LABEL, STATUS_LABEL, STATUSES, TYPE_LABEL, money, titleOf, when } from '@/catalog'
import { createdSortFilter } from '@/components/createdSort'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import PageHeader from '@/components/PageHeader.vue'
import StatusPill from '@/components/StatusPill.vue'

const toast = useToast()
const table = ref<{ refresh: () => Promise<void> } | null>(null)
const canCreate = computed(() => allowed('auction.create'))
const filters: FilterConfig[] = [
  createdSortFilter(),
  { key: 'title', type: 'text', label: 'Название', placeholder: 'Часть названия' },
  { key: 'format', type: 'select', label: 'Формат', options: [{ value: '', title: 'Все' }, ...FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))] },
  { key: 'type', type: 'select', label: 'Тип', options: [{ value: '', title: 'Все' }, ...AUCTION_TYPES.map((item) => ({ value: item, title: TYPE_LABEL[item] }))] },
  { key: 'status', type: 'select', label: 'Статус', options: [{ value: '', title: 'Все' }, ...STATUSES.map((item) => ({ value: item, title: STATUS_LABEL[item] }))] },
]

const columns: Column[] = [
  { key: 'title', header: 'Название' },
  { key: 'format', header: 'Формат' },
  { key: 'type', header: 'Тип' },
  { key: 'status', header: 'Статус' },
  { key: 'floor_price', header: 'Ставка' },
  { key: 'payment_model', header: 'Оплата' },
  { key: 'created_at', header: 'Создан' },
]

const actions = computed<Action<Auction>[]>(() => {
  const list: Action<Auction>[] = []
  if (allowed('auction.update')) {
    list.push({
      id: 'ask',
      label: 'Ask',
      handler: (item) => void copyAsk(item),
    })
  }
  if (allowed('auction.delete')) {
    list.push({
      id: 'delete',
      label: 'Удалить',
      class: 'btn-danger',
      handler: async (item: Auction) => {
        if (!window.confirm(`Удалить аукцион «${titleOf(item.title)}»?`)) return
        await demand.auctions.remove(item.id)
        toast.success('Аукцион удалён', { position: 'top-right' })
        await table.value?.refresh()
      },
    })
  }
  return list
})

async function copyAsk(item: Auction) {
  try {
    const url = await auctionAskURL(item.format, item.id)
    await navigator.clipboard.writeText(url)
    toast.success('Ссылка скопирована', { position: 'top-right' })
  } catch {
    toast.error('Не удалось скопировать ссылку', { position: 'top-right' })
  }
}
</script>
