<template>
  <div>
    <PageHeader title="Кампании" subtitle="Объявления, ставка и кому их показывать.">
      <router-link v-if="!unverified" to="/campaigns/new" class="btn btn-primary">+ Новая кампания</router-link>
    </PageHeader>
    <section v-if="unverified" class="card mb-4 flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-white/70">Подтвердите почту, чтобы создать кампанию.</p>
      <button class="btn btn-primary" type="button" :disabled="mailBusy" @click="sendMail">Отправить ещё раз</button>
    </section>
    <DataTable v-if="ready" ref="table" :client="api" data-url="/campaigns" :columns="columns" :actions="actions" :filters-config="filters" row-key="id" row-clickable @row-click="open">
      <template #title="{ item }">
        <router-link :to="`/campaigns/${item.id}`" class="font-medium text-white hover:text-pink-200">
          {{ titleOf(item.title) }}
        </router-link>
        <p class="mt-0.5 font-mono text-[11px] text-white/35">{{ item.id }}</p>
      </template>
      <template #format="{ item }">{{ FORMAT_LABEL[(item as Campaign).format] }}</template>
      <template #status="{ item }"><StatusPill :status="(item as Campaign).status" /></template>
      <template #creative_rotation_type="{ item }">{{ ROTATION_LABEL[(item as Campaign).creative_rotation_type] }}</template>
      <template #payment_model="{ item }">{{ PAYMENT_LABEL[(item as Campaign).payment_model] }}</template>
      <template #cpm="{ item }">{{ money((item as Campaign).cpm) }}</template>
      <template #created_at="{ item }">{{ when((item as Campaign).created_at) }}</template>
      <template #buy="{ item }"><BuyCheck :campaign-id="(item as Campaign).id" /></template>
    </DataTable>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { account } from '@/api/account'
import { allowed, currentMe } from '@/api/access'
import { api } from '@/api/client'
import { demand } from '@/api/demand'
import type { Campaign, Person } from '@/api/types'
import { FORMAT_LABEL, FORMATS, PAYMENT_LABEL, ROTATION_LABEL, STATUS_LABEL, STATUSES, canPause, money, pauseLabel, pausedStatus, titleOf, when } from '@/catalog'
import BuyCheck from '@/components/campaign/BuyCheck.vue'
import { createdSortFilter } from '@/components/createdSort'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import PageHeader from '@/components/PageHeader.vue'
import StatusPill from '@/components/StatusPill.vue'

const toast = useToast()
const router = useRouter()
const table = ref<{ refresh: () => Promise<void> } | null>(null)
const ready = ref(false)
const people = ref<Person[]>([])
const seeAll = computed(() => allowed('campaign.see_all'))
const unverified = computed(() => currentMe().value?.email_verified !== true)
const mailBusy = ref(false)

async function sendMail() {
  mailBusy.value = true
  try {
    await account.sendEmail()
    toast.success('Письмо отправлено. После перехода по ссылке обновите страницу.', { position: 'top-right' })
  } finally {
    mailBusy.value = false
  }
}
function open(item: Campaign) {
  router.push(`/campaigns/${item.id}`)
}

const filters = computed<FilterConfig[]>(() => {
  const list: FilterConfig[] = [
    createdSortFilter(),
    { key: 'title', type: 'text', label: 'Название', placeholder: 'Часть названия' },
    { key: 'format', type: 'select', label: 'Формат', options: [{ value: '', title: 'Все' }, ...FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))] },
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

onMounted(async () => {
  if (seeAll.value) {
    try {
      people.value = await demand.users.list()
    } catch {
      people.value = []
    }
  }
  ready.value = true
})

const columns: Column[] = [
  { key: 'title', header: 'Название' },
  { key: 'format', header: 'Формат' },
  { key: 'status', header: 'Статус' },
  { key: 'creative_rotation_type', header: 'Ротация' },
  { key: 'payment_model', header: 'Оплата' },
  { key: 'cpm', header: 'CPM' },
  { key: 'created_at', header: 'Создан' },
  { key: 'buy', header: 'Покупка', sortable: false },
]

const actions = computed<Action<Campaign>[]>(() => [
  {
    id: 'toggle',
    label: (item: Campaign) => pauseLabel(item.status),
    class: 'btn-ghost',
    show: (item: Campaign) => canPause(item.status),
    handler: async (item: Campaign) => {
      await demand.campaigns.update(item.id, {
        title: item.title || '',
        format: item.format,
        status: pausedStatus(item.status),
        payment_model: item.payment_model,
        creative_rotation_type: item.creative_rotation_type,
        cpm: item.cpm ?? 0,
        categories: item.categories || [],
      })
      toast.success(item.status === 'active' ? 'Кампания на паузе' : 'Кампания запущена', { position: 'top-right' })
      await table.value?.refresh()
    },
  },
  {
    id: 'delete',
    label: 'Удалить',
    class: 'btn-danger',
    show: (item: Campaign) => allowed('campaign.delete_all') || (!!item.owner_id && item.owner_id === currentMe().value?.id),
    handler: async (item: Campaign) => {
      if (!window.confirm(`Удалить кампанию «${titleOf(item.title)}»?`)) return
      await demand.campaigns.remove(item.id)
      toast.success('Кампания удалена', { position: 'top-right' })
      await table.value?.refresh()
    },
  },
])
</script>
