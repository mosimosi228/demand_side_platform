<template>
  <DataTable
    :client="api"
    data-url="/stats"
    :columns="columns"
    :filters-config="filters"
    :extra-params="extra"
    row-key="group_key"
    empty-text="Нет статистики за выбранные дни"
  >
    <template #group_key="{ item }">
      <span class="font-medium text-white">{{ item.title || item.group_key }}</span>
      <p v-if="item.title && item.title !== item.group_key" class="font-mono text-[11px] text-white/35">{{ item.group_key }}</p>
    </template>
    <template #bids="{ item }">{{ n(item.bids) }}</template>
    <template #nurls="{ item }">{{ n(item.nurls) }}</template>
    <template #impressions="{ item }">{{ n(item.impressions) }}</template>
    <template #clicks="{ item }">{{ n(item.clicks) }}</template>
    <template #ctr="{ item }">{{ ctr(item.clicks, item.impressions) }}</template>
    <template #spend_micros="{ item }">{{ money(item.spend_micros / 1_000_000) }}</template>
  </DataTable>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { allPages, demand } from '@/api/demand'
import type { Auction, Campaign, Source, TargetListItem, TargetLists } from '@/api/types'
import { FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, TARGET_DIMENSIONS, money, titleOf } from '@/catalog'
import DataTable, { type Column, type FilterConfig } from '@/components/DataTable.vue'

const props = defineProps<{ campaignId?: string }>()

const today = new Date()
const weekAgo = new Date(today)
weekAgo.setDate(today.getDate() - 6)

const campaigns = ref<Campaign[]>([])
const auctions = ref<Auction[]>([])
const sources = ref<Source[]>([])
const lists = ref<TargetLists | null>(null)

function n(value: number | undefined) {
  return Number(value || 0).toLocaleString('ru-RU')
}

function ctr(clicks: number | undefined, impressions: number | undefined) {
  const shown = Number(impressions || 0)
  if (!shown) return '0.00%'
  return `${((Number(clicks || 0) / shown) * 100).toFixed(2)}%`
}

function opts(items: TargetListItem[] | undefined) {
  return (items || []).map((item) => ({ value: String(item.id), title: item.name || String(item.id) }))
}

function dimOpts(key: string) {
  return (TARGET_DIMENSIONS.find((item) => item.key === key)?.options || []).map((item) => ({
    value: String(item.id),
    title: item.name,
  }))
}

const extra = computed(() => (props.campaignId ? { campaign_id: props.campaignId } : {}))

const columns: Column[] = [
  { key: 'group_key', header: 'Срез' },
  { key: 'bids', header: 'Ставки' },
  { key: 'nurls', header: 'Nurl' },
  { key: 'impressions', header: 'Показы' },
  { key: 'clicks', header: 'Клики' },
  { key: 'ctr', header: 'CTR', sortable: false },
  { key: 'spend_micros', header: 'Расход' },
]

const groupOptions = computed(() => {
  const all = [
    { value: 'date', title: 'По дням' },
    { value: 'campaign', title: 'Кампания' },
    { value: 'creative', title: 'Креатив' },
    { value: 'auction', title: 'Аукцион' },
    { value: 'source', title: 'Источник' },
    { value: 'site', title: 'Площадка' },
    { value: 'country', title: 'Страна' },
    { value: 'os', title: 'ОС' },
    { value: 'device_model', title: 'Модель' },
    { value: 'device_lang', title: 'Язык' },
    { value: 'isp', title: 'ISP' },
    { value: 'carrier', title: 'Оператор' },
    { value: 'client', title: 'Браузер' },
    { value: 'client_version', title: 'Версия браузера' },
    { value: 'format', title: 'In-web / In-app' },
    { value: 'auction_format', title: 'Формат' },
    { value: 'payment', title: 'Оплата' },
    { value: 'device_type', title: 'Тип устройства' },
    { value: 'is_ipv6', title: 'IPv6' },
    { value: 'is_mobile', title: 'Тип сети' },
  ]
  return props.campaignId ? all.filter((item) => item.value !== 'campaign') : all
})

const filters = computed<FilterConfig[]>(() => {
  const view = 'Вид'
  const period = 'Период'
  const inventory = 'Инвентарь'
  const targeting = 'Таргетинг'
  const list: FilterConfig[] = [
    {
      key: 'group_by',
      label: 'Группировка',
      type: 'select',
      required: true,
      disableAll: true,
      group: 'view',
      groupLabel: view,
      defaultValue: props.campaignId ? 'date' : 'campaign',
      options: groupOptions.value,
    },
    {
      key: 'period',
      label: 'Период',
      type: 'date',
      required: true,
      group: 'period',
      groupLabel: period,
      defaultValue: [weekAgo, today],
    },
  ]
  if (!props.campaignId) {
    list.push({
      key: 'campaign_id',
      label: 'Кампания',
      type: 'multiselect',
      group: 'inventory',
      groupLabel: inventory,
      options: campaigns.value.map((item) => ({ value: item.id, title: titleOf(item.title) })),
    })
  }
  list.push(
    {
      key: 'auction_id',
      label: 'Аукцион',
      type: 'multiselect',
      group: 'inventory',
      groupLabel: inventory,
      options: auctions.value.map((item) => ({ value: item.id, title: titleOf(item.title) })),
    },
    {
      key: 'source_id',
      label: 'Источник',
      type: 'multiselect',
      group: 'inventory',
      groupLabel: inventory,
      options: sources.value.map((item) => ({ value: item.id, title: item.name || item.source_id })),
    },
    { key: 'site_id', label: 'Площадка', type: 'multiselect', group: 'inventory', groupLabel: inventory, options: opts(lists.value?.site) },
    { key: 'country', label: 'Страна', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.country) },
    { key: 'os', label: 'ОС', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.os) },
    { key: 'isp', label: 'ISP', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.isp) },
    { key: 'carrier', label: 'Оператор', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.carrier) },
    { key: 'client', label: 'Браузер', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.client) },
    { key: 'device_model', label: 'Модель', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.device_model) },
    { key: 'device_lang', label: 'Язык', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.device_lang) },
    { key: 'client_version', label: 'Версия браузера', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: opts(lists.value?.client_version) },
    { key: 'device_type', label: 'Тип устройства', type: 'multiselect', group: 'targeting', groupLabel: targeting, options: dimOpts('device_type') },
    {
      key: 'format',
      label: 'In-web / In-app',
      type: 'select',
      group: 'targeting',
      groupLabel: targeting,
      options: [
        { value: '', title: 'Все' },
        { value: 'in_web', title: 'In-web' },
        { value: 'in_app', title: 'In-app' },
      ],
    },
    {
      key: 'auction_format',
      label: 'Формат',
      type: 'select',
      group: 'targeting',
      groupLabel: targeting,
      options: [{ value: '', title: 'Все' }, ...FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))],
    },
    {
      key: 'payment',
      label: 'Оплата',
      type: 'select',
      group: 'targeting',
      groupLabel: targeting,
      options: [{ value: '', title: 'Все' }, ...PAYMENTS.map((item) => ({ value: item, title: PAYMENT_LABEL[item] }))],
    },
    {
      key: 'is_ipv6',
      label: 'IPv6',
      type: 'select',
      group: 'targeting',
      groupLabel: targeting,
      options: [{ value: '', title: 'Все' }, ...dimOpts('is_ipv6')],
    },
    {
      key: 'is_mobile',
      label: 'Тип сети',
      type: 'select',
      group: 'targeting',
      groupLabel: targeting,
      options: [{ value: '', title: 'Все' }, ...dimOpts('is_mobile_network')],
    },
  )
  return list
})

onMounted(async () => {
  const [campRows, auctionRows, sourceRows, listRows] = await Promise.all([
    props.campaignId ? Promise.resolve([] as Campaign[]) : allPages((page) => demand.campaigns.list(page, 200)).catch(() => [] as Campaign[]),
    allPages((page) => demand.auctions.list(page, 200)).catch(() => [] as Auction[]),
    demand.sources.list().catch(() => [] as Source[]),
    demand.targetLists.list().catch(() => null),
  ])
  campaigns.value = campRows
  auctions.value = auctionRows
  sources.value = sourceRows
  lists.value = listRows
})
</script>
