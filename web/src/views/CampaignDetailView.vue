<template>
  <div>
    <PageHeader v-if="campaign" :kicker="FORMAT_LABEL[campaign.format]" :title="titleOf(campaign.title)" :subtitle="campaign.id">
      <StatusPill :status="campaign.status" />
      <router-link v-if="tab === 'creatives'" :to="`/campaigns/${campaign.id}/creatives/new`" class="btn btn-primary">+ Новый креатив</router-link>
      <button v-if="canRemove" class="btn btn-danger" @click="remove">Удалить</button>
    </PageHeader>
    <p v-else-if="loading" class="text-sm text-white/45">Загрузка…</p>
    <EmptyNote v-else-if="error">{{ error }}</EmptyNote>
    <EmptyNote v-else>Кампания не найдена.</EmptyNote>

    <template v-if="campaign">
      <nav class="mb-5 flex flex-wrap gap-2">
        <button v-for="item in tabs" :key="item.id" type="button" class="btn py-2 text-xs" :class="tab === item.id ? 'btn-primary' : 'btn-ghost'" @click="tab = item.id">
          {{ item.label }}
        </button>
      </nav>

      <section v-if="tab === 'general'" class="space-y-6">
        <form class="grid gap-4" @submit.prevent="saveCampaign">
          <div class="flex justify-end">
            <button class="btn btn-primary" :disabled="busy">Сохранить</button>
          </div>
          <div class="card grid gap-4">
          <Field label="Название">
            <input v-model="form.title" class="input" maxlength="255" :placeholder="titlePlaceholder" />
          </Field>
          <div class="grid items-end gap-4 sm:grid-cols-2">
            <Field label="Формат">
              <SelectField v-model="form.format" :options="formatOptions" :allow-empty="false" disabled />
            </Field>
            <Field label="Статус" :hint="statusHint">
              <SelectField v-model="form.status" :options="statusFieldOptions" :allow-empty="false" :disabled="statusLocked" />
            </Field>
            <Field v-if="canAssign" label="Владелец" hint="Кому принадлежит кампания.">
              <SelectField v-model="form.owner_id" :options="ownerOptions" :allow-empty="false" />
            </Field>
            <Field label="За что платим">
              <SelectField v-model="form.payment_model" :options="paymentOptions" :allow-empty="false" />
            </Field>
            <Field label="Как чередовать объявления">
              <SelectField v-model="form.creative_rotation_type" :options="rotationOptions" :allow-empty="false" />
            </Field>
            <Field label="Ставка (CPM, $)" hint="Минимум 0.0010 CPM, шаг 0.0001, и не ниже самого высокого floor уже привязанных аукционов. Победитель выпадает по доле ставки.">
              <input v-model.number="form.cpm" class="input" type="number" min="0.001" step="0.0001" required />
              <p v-if="cpmError" class="mt-1.5 text-sm text-red-300">{{ cpmError }}</p>
            </Field>
          </div>
          <Field label="О чём реклама">
            <CategorySelect v-model="form.categories" />
            <p class="text-xs text-white/40">Если ничего не выбрать, кампания сохранится как «порно».</p>
          </Field>
          </div>
        </form>
        <section class="grid gap-6 lg:grid-cols-2">
          <div>
            <h2 class="mb-3 font-display text-xl">Доступные аукционы</h2>
            <p class="mb-3 text-sm text-white/45">Формат {{ FORMAT_LABEL[campaign.format] }}, оплата {{ PAYMENT_LABEL[campaign.payment_model] }}</p>
            <div class="space-y-3">
              <article v-for="item in freeAuctions" :key="item.id" class="card flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <router-link :to="`/auctions/${item.id}`" class="font-medium text-white hover:text-pink-200">{{ titleOf(item.title) }}</router-link>
                  <p class="font-mono text-[11px] text-white/35">{{ item.id }}</p>
                  <p class="mt-2 flex flex-wrap items-center gap-2 text-xs text-white/55">
                    <StatusPill :status="item.status" />
                    <span>{{ PAYMENT_LABEL[item.payment_model] }}</span>
                    <span>ставка {{ money(item.floor_price) }}</span>
                  </p>
                </div>
                <button type="button" class="btn btn-primary shrink-0 py-1.5 text-xs" :disabled="busy" @click="attach(item.id)">Прикрепить</button>
              </article>
              <EmptyNote v-if="!freeAuctions.length">Нет аукционов этого формата и оплаты.</EmptyNote>
            </div>
          </div>
          <div>
            <h2 class="mb-3 font-display text-xl">Прикреплённые</h2>
            <p class="mb-3 text-sm text-white/45">Уже участвуют в этой кампании.</p>
            <div class="space-y-3">
              <article v-for="item in attachedAuctions" :key="item.id" class="card flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <router-link :to="`/auctions/${item.id}`" class="font-medium text-white hover:text-pink-200">{{ titleOf(item.title) }}</router-link>
                  <p class="font-mono text-[11px] text-white/35">{{ item.id }}</p>
                  <p class="mt-2 flex flex-wrap items-center gap-2 text-xs text-white/55">
                    <StatusPill :status="item.status" />
                    <span>{{ PAYMENT_LABEL[item.payment_model] }}</span>
                    <span>ставка {{ money(item.floor_price) }}</span>
                  </p>
                </div>
                <button type="button" class="btn btn-danger shrink-0 py-1.5 text-xs" :disabled="busy" @click="detach(item.id)">Открепить</button>
              </article>
              <EmptyNote v-if="!attachedAuctions.length">Нет прикреплённых аукционов.</EmptyNote>
            </div>
          </div>
        </section>
      </section>

      <TargetBoard v-else-if="tab === 'targets'" :campaign-id="campaign.id" :format="campaign.format" :targets="targets" @changed="reloadTargets" />
      <LimitBoard v-else-if="tab === 'limits'" :campaign-id="campaign.id" :limits="limits" @changed="reloadLimits" />
      <ScheduleBoard v-else-if="tab === 'schedule'" :campaign-id="campaign.id" />
      <ListBoard v-else-if="tab === 'lists'" :campaign-id="campaign.id" :rows="lists" :targets="targets" @changed="reloadLists" />
      <PriceBoard v-else-if="tab === 'prices'" :campaign-id="campaign.id" />
      <StatsBoard v-else-if="tab === 'stats'" :campaign-id="campaign.id" />

      <DataTable
        v-else
        :rows="creatives"
        row-key="id"
        :columns="creativeColumns"
        :actions="creativeActions"
        :filters-config="creativeFilters"
        row-clickable
        empty-text="Креативов нет"
        @row-click="openCreative"
      >
        <template #preview="{ item }">
          <img v-if="thumbs[item.id]" :src="thumbs[item.id]" alt="" class="h-12 w-16 rounded-lg object-cover" />
          <span v-else class="inline-flex h-12 w-16 items-center justify-center rounded-lg bg-white/5 text-white/55" title="Ссылка">
            <LinkIcon class="h-5 w-5" />
          </span>
        </template>
        <template #name="{ item }">
          <span class="font-medium">{{ item.name || '—' }}</span>
        </template>
        <template #target_url="{ item }">
          <span class="break-all">{{ item.target_url }}</span>
        </template>
        <template #weight="{ item }">
          <input
            class="input w-20 py-1"
            type="number"
            min="1"
            :value="item.weight"
            @change="setWeight(item, Number(($event.target as HTMLInputElement).value))"
          />
        </template>
        <template #ctr="{ item }">{{ ctrPercent(item.ctr) }}</template>
        <template #start_at="{ item }">{{ when(item.start_at) }}</template>
        <template #end_at="{ item }">{{ when(item.end_at) }}</template>
        <template #created_at="{ item }">{{ when(item.created_at) }}</template>
        <template #status="{ item }"><StatusPill :status="item.status" /></template>
      </DataTable>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import axios from 'axios'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { LinkIcon } from '@heroicons/vue/24/outline'
import { allPages, demand } from '@/api/demand'
import { previewURL } from '@/api/preview'
import type { Auction, Campaign, CampaignAuction, CampaignLimit, CampaignList, CampaignTarget, Creative, Format, PaymentModel, Person, Rotation, Status } from '@/api/types'
import { allowed, currentMe } from '@/api/access'
import { FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, ROTATION_LABEL, ROTATIONS, STATUS_LABEL, bidStepError, campaignKind, canPause, ctrPercent, money, pauseLabel, pausedStatus, placeByCreated, statusChoices, statusFieldLocked, titleOf, when } from '@/catalog'
import CategorySelect from '@/components/CategorySelect.vue'
import { createdSortFilter } from '@/components/createdSort'
import DataTable, { type Action, type Column, type FilterConfig } from '@/components/DataTable.vue'
import SelectField from '@/components/SelectField.vue'
import EmptyNote from '@/components/EmptyNote.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import StatusPill from '@/components/StatusPill.vue'
import LimitBoard from '@/components/campaign/LimitBoard.vue'
import ScheduleBoard from '@/components/campaign/ScheduleBoard.vue'
import ListBoard from '@/components/campaign/ListBoard.vue'
import PriceBoard from '@/components/campaign/PriceBoard.vue'
import StatsBoard from '@/components/campaign/StatsBoard.vue'
import TargetBoard from '@/components/campaign/TargetBoard.vue'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const campaign = ref<Campaign | null>(null)
const loading = ref(true)
const error = ref('')
const busy = ref(false)
const tab = ref<'general' | 'targets' | 'limits' | 'schedule' | 'lists' | 'prices' | 'creatives' | 'stats'>('general')
const tabs = [
  { id: 'general' as const, label: 'Общее' },
  { id: 'targets' as const, label: 'Таргеты' },
  { id: 'limits' as const, label: 'Лимиты' },
  { id: 'schedule' as const, label: 'Расписание' },
  { id: 'lists' as const, label: 'Списки' },
  { id: 'prices' as const, label: 'Индивидуальные ставки' },
  { id: 'creatives' as const, label: 'Креативы' },
  { id: 'stats' as const, label: 'Статистика' },
]
const cpmError = ref('')
const links = ref<CampaignAuction[]>([])
const auctions = ref<Auction[]>([])
const limits = ref<CampaignLimit[]>([])
const lists = ref<CampaignList[]>([])
const targets = ref<CampaignTarget[]>([])
const creatives = ref<Creative[]>([])
const thumbs = ref<Record<string, string>>({})
const creativeColumns: Column[] = [
  { key: 'preview', header: 'Вид', sortable: false },
  { key: 'name', header: 'Название' },
  { key: 'target_url', header: 'Ссылка' },
  { key: 'weight', header: 'Вес', sortable: false },
  { key: 'ctr', header: 'CTR', sortable: false },
  { key: 'start_at', header: 'Старт' },
  { key: 'end_at', header: 'Окончание' },
  { key: 'created_at', header: 'Создан' },
  { key: 'status', header: 'Статус' },
]
const creativeFilters: FilterConfig[] = [createdSortFilter()]
const creativeActions: Action<Creative>[] = [
  { id: 'edit', label: 'Редактировать', handler: (item) => openCreative(item) },
  {
    id: 'toggle',
    label: (item) => pauseLabel(item.status),
    class: 'btn-ghost',
    show: (item) => canPause(item.status),
    handler: (item) => void pauseCreative(item),
  },
  { id: 'delete', label: 'Удалить', class: 'btn-danger', handler: (item) => void removeCreative(item.id) },
]
const people = ref<Person[]>([])
const savedStatus = ref<Status>('moderated')
const canAssign = computed(() => allowed('campaign.update_all'))
const canModerate = computed(() => allowed('campaign.moderate_status'))
const canRemove = computed(() => allowed('campaign.delete_all') || (!!campaign.value?.owner_id && campaign.value.owner_id === currentMe().value?.id))
const statusOptions = computed(() => statusChoices(savedStatus.value, canModerate.value, false))
const statusFieldOptions = computed(() => statusOptions.value.map((item) => ({ value: item, title: STATUS_LABEL[item] })))
const formatOptions = FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))
const paymentOptions = PAYMENTS.map((item) => ({ value: item, title: PAYMENT_LABEL[item] }))
const rotationOptions = ROTATIONS.map((item) => ({ value: item, title: ROTATION_LABEL[item] }))
const ownerOptions = computed(() => people.value.map((person) => ({ value: person.id, title: person.email || person.username })))
const statusLocked = computed(() => statusFieldLocked(savedStatus.value, canModerate.value, false))
const statusHint = computed(() => {
  if (canModerate.value) return ''
  if (savedStatus.value === 'active' || savedStatus.value === 'inactive') return 'Включить или выключить. На модерацию не отправляет.'
  return 'Сохранение отправит на модерацию.'
})
const form = reactive({
  title: '',
  format: 'display' as Format,
  status: 'moderated' as Status,
  payment_model: 'per_show' as PaymentModel,
  creative_rotation_type: 'weight' as Rotation,
  cpm: 0,
  categories: [] as string[],
  owner_id: '',
})
const owned = ref<Campaign[]>([])
const titlePlaceholder = computed(() => {
  const self = campaign.value ? { id: campaign.value.id, created_at: campaign.value.created_at } : undefined
  return `${campaignKind(form.format)} #${placeByCreated(owned.value, self)}`
})

const id = computed(() => String(route.params.id))
const linkedAuctionIds = computed(() => new Set(links.value.map((item) => item.auction_id)))
function byTitle(a: Auction, b: Auction) {
  return titleOf(a.title).localeCompare(titleOf(b.title), 'ru')
}
const freeAuctions = computed(() =>
  auctions.value
    .filter((item) => item.format === campaign.value?.format && item.payment_model === campaign.value?.payment_model && !linkedAuctionIds.value.has(item.id))
    .sort(byTitle),
)
const attachedAuctions = computed(() =>
  links.value
    .map((link) => auctions.value.find((item) => item.id === link.auction_id))
    .filter((item): item is Auction => Boolean(item))
    .sort(byTitle),
)

function fillForm(row: Campaign) {
  form.title = row.title || ''
  form.format = row.format
  savedStatus.value = row.status
  form.status = row.status
  form.owner_id = row.owner_id || ''
  form.payment_model = row.payment_model
  form.creative_rotation_type = row.creative_rotation_type
  form.cpm = row.cpm ?? 0
  form.categories = [...(row.categories || [])]
}

async function loadOwned(ownerId: string) {
  if (!ownerId) {
    owned.value = []
    return
  }
  const rows = await allPages((page) => demand.campaigns.list(page, 200, { owner_id: ownerId }))
  owned.value = rows.filter((row) => row.owner_id === ownerId)
}

watch(() => form.owner_id, (ownerId) => {
  void loadOwned(ownerId)
})

function saveError(err: unknown) {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as { error?: string } | undefined
    if (data?.error) return data.error
  }
  return 'Не удалось сохранить кампанию.'
}

async function saveCampaign() {
  if (!campaign.value) return
  cpmError.value = ''
  cpmError.value = bidStepError(form.cpm)
  if (cpmError.value) return
  busy.value = true
  try {
    campaign.value = await demand.campaigns.update(campaign.value.id, {
      title: form.title.trim(),
      format: campaign.value.format,
      status: form.status,
      payment_model: form.payment_model,
      ...(canAssign.value ? { owner_id: form.owner_id } : {}),
      creative_rotation_type: form.creative_rotation_type,
      cpm: form.cpm,
      categories: form.categories,
    })
    fillForm(campaign.value)
    links.value = await demand.links.byCampaign(campaign.value.id)
    toast.success('Кампания сохранена', { position: 'top-right' })
  } catch (err) {
    cpmError.value = saveError(err)
  } finally {
    busy.value = false
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    campaign.value = await demand.campaigns.get(id.value)
    fillForm(campaign.value)
    if (canAssign.value) people.value = await demand.users.list()
    const current = campaign.value
    const [linkRows, auctionRows, limitRows, listRows, targetRows, creativeRows] = await Promise.all([
      demand.links.byCampaign(current.id),
      allPages((page) => demand.auctions.list(page, 200, { attach_campaign_id: current.id })),
      demand.limits.list(current.id),
      demand.lists.list(current.id),
      demand.targets.list(current.id),
      allPages((page) => demand.creatives.list(current.id, page, 200)),
    ])
    links.value = linkRows
    auctions.value = auctionRows
    limits.value = limitRows
    lists.value = listRows
    targets.value = targetRows
    creatives.value = creativeRows
  } catch {
    error.value = 'Не удалось загрузить кампанию.'
    campaign.value = null
  } finally {
    loading.value = false
  }
}

async function reloadTargets() {
  if (!campaign.value) return
  targets.value = await demand.targets.list(campaign.value.id)
}

async function reloadLimits() {
  if (!campaign.value) return
  limits.value = await demand.limits.list(campaign.value.id)
}

async function reloadLists() {
  if (!campaign.value) return
  lists.value = await demand.lists.list(campaign.value.id)
}

async function attach(auctionId: string) {
  if (!campaign.value) return
  busy.value = true
  try {
    await demand.links.create(auctionId, campaign.value.id)
    links.value = await demand.links.byCampaign(campaign.value.id)
    toast.success('Аукцион прикреплён', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}

async function detach(auctionId: string) {
  if (!campaign.value) return
  busy.value = true
  try {
    await demand.links.remove(auctionId, campaign.value.id)
    links.value = links.value.filter((item) => item.auction_id !== auctionId)
  } finally {
    busy.value = false
  }
}

async function loadThumbs() {
  const format = campaign.value?.format
  const next: Record<string, string> = {}
  await Promise.all(
    creatives.value.map(async (item) => {
      try {
        if (format === 'display') {
          const row = await demand.displaySettings.get(item.id)
          next[item.id] = row.image_url ? await previewURL(row.image_url) : ''
        } else if (format === 'native') {
          const assets = await demand.assets.list(item.id)
          const raw = assets.find((asset) => asset.image_url)?.image_url || ''
          next[item.id] = raw ? await previewURL(raw) : ''
        } else {
          next[item.id] = ''
        }
      } catch {
        next[item.id] = ''
      }
    }),
  )
  thumbs.value = next
}

function openCreative(item: Creative) {
  if (!campaign.value) return
  router.push(`/campaigns/${campaign.value.id}/creatives/${item.id}/edit`)
}

async function pauseCreative(item: Creative) {
  if (!canPause(item.status)) return
  const row = await demand.creatives.update(item.id, {
    campaign_id: item.campaign_id,
    status: pausedStatus(item.status),
    weight: item.weight,
    start_at: item.start_at,
    end_at: item.end_at || '',
    name: item.name || '',
    positions: item.positions || [],
    target_url: item.target_url,
    adomain: item.adomain || [],
  })
  const index = creatives.value.findIndex((creative) => creative.id === item.id)
  if (index >= 0) creatives.value[index] = row
  toast.success(row.status === 'inactive' ? 'Креатив на паузе' : 'Креатив запущен', { position: 'top-right' })
}

async function setWeight(item: Creative, weight: number) {
  if (!Number.isFinite(weight) || weight < 1 || weight === item.weight) return
  const row = await demand.creatives.update(item.id, {
    campaign_id: item.campaign_id,
    status: item.status,
    weight,
    start_at: item.start_at,
    end_at: item.end_at || '',
    name: item.name || '',
    positions: item.positions || [],
    target_url: item.target_url,
    adomain: item.adomain || [],
  })
  const index = creatives.value.findIndex((creative) => creative.id === item.id)
  if (index >= 0) creatives.value[index] = row
}

async function removeCreative(creativeId: string) {
  if (!window.confirm('Удалить креатив?')) return
  await demand.creatives.remove(creativeId)
  creatives.value = creatives.value.filter((item) => item.id !== creativeId)
}

async function remove() {
  if (!campaign.value || !window.confirm('Удалить кампанию?')) return
  await demand.campaigns.remove(campaign.value.id)
  router.push('/campaigns')
}

watch(creatives, () => void loadThumbs())

onMounted(load)
</script>
