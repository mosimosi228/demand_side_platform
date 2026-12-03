<template>
  <div class="space-y-6">
    <PageHeader kicker="Подбор" title="Тест аукциона" subtitle="Кто выиграет показ на этом аукционе." />
    <div class="flex flex-wrap items-center justify-end gap-2">
      <button type="button" class="btn btn-ghost" :disabled="running" @click="resetForm">Сбросить в «Любой»</button>
      <button type="button" class="btn btn-primary" :disabled="running || !form.auction_id" @click="runTest">
        {{ running ? 'Подбор…' : 'Запустить тест' }}
      </button>
    </div>

    <section class="card space-y-4">
      <div class="grid items-end gap-4 md:grid-cols-2 xl:grid-cols-3">
        <Field label="Аукцион">
          <SelectField v-model="form.auction_id" :options="auctionOptions" placeholder="Выберите аукцион" />
        </Field>
        <Field v-if="selectedAuction" label="Формат">
          <input class="input" disabled :value="FORMAT_LABEL[selectedAuction.format]" />
        </Field>
        <Field v-if="selectedAuction" label="Floor / fixed">
          <input class="input" disabled :value="`${money(selectedAuction.floor_price)}${selectedAuction.is_fixed_price ? ' · фикс' : ''}`" />
        </Field>
        <Field label="Bidfloor, $" hint="Пусто — floor аукциона.">
          <input v-model="form.bidfloor" class="input" type="number" min="0" step="0.001" placeholder="Любой / floor аукциона" />
        </Field>
        <Field label="Источник">
          <SelectField v-model="form.source_id" :options="sourceOptions" placeholder="Любой из списка" />
        </Field>
        <Field label="IP">
          <input v-model="form.ip" class="input" placeholder="Любой из списка" />
        </Field>
        <Field label="Площадка">
          <input v-model="form.site_id" class="input" placeholder="site.id или app.id" />
        </Field>
        <Field label="Спот">
          <input v-model="form.spot_id" class="input" placeholder="Любой из списка" />
        </Field>
        <Field label="Домен">
          <input v-model="form.domain" class="input" placeholder="Любой из списка" />
        </Field>
        <Field label="In-app / In-web" hint="Пусто — случайно одно из двух. В запросе будет только site или только app.">
          <SelectField v-model="form.is_in_app" :options="inAppOptions" placeholder="Любой из списка" />
        </Field>
        <Field v-if="form.is_in_app === '1'" label="Bundle" hint="Пусто — случайный из списка.">
          <input v-model="form.bundle" class="input" placeholder="com.example.app" />
        </Field>
      </div>

      <div class="grid items-end gap-4 md:grid-cols-2 xl:grid-cols-3">
        <Field v-for="dim in dictFields" :key="dim.key" :label="dim.label">
          <SelectField v-model="form[dim.key]" :options="labeledIds(dim.options)" placeholder="Любой из списка" />
        </Field>
      </div>

      <div class="grid gap-4 md:grid-cols-2">
        <Field label="Категории площадки" hint="Пусто — случайная из списка (без порно, если аукцион его не принимает).">
          <CategorySelect v-model="form.categories" />
        </Field>
        <Field label="bcat" hint="Пусто — без блокировки категорий.">
          <CategorySelect v-model="form.bcat" />
        </Field>
      </div>
      <Field label="badv" hint="Домены через запятую. Пусто — без блокировки.">
        <input v-model="form.badv" class="input" placeholder="example.com, ads.example" />
      </Field>

      <div v-if="showsPosition" class="grid items-end gap-4 md:grid-cols-3">
        <Field label="Позиция" hint="Пусто — в запросе позиции нет, креатив по ней не режется.">
          <SelectField v-model="form.pos" :options="positionOptions" placeholder="Не указана" />
        </Field>
      </div>

      <template v-if="selectedAuction?.format === 'display'">
        <h2 class="font-display text-lg">Display</h2>
        <div class="grid items-end gap-4 md:grid-cols-3">
          <Field label="Размер баннера">
            <SelectField v-model="form.banner_size" :options="bannerSizeOptions" placeholder="Любой из списка" />
          </Field>
          <Field label="MIME">
            <SelectField v-model="form.banner_mime" :options="displayMimeOptions" placeholder="Любой из списка" />
          </Field>
          <Field label="Запрет iframe">
            <SelectField v-model="form.banner_no_iframe" :options="iframeOptions" placeholder="Любой из списка" />
          </Field>
        </div>
      </template>

      <template v-else-if="selectedAuction?.format === 'video'">
        <h2 class="font-display text-lg">Video</h2>
        <div class="grid items-end gap-4 md:grid-cols-3">
          <Field label="MIME">
            <SelectField v-model="form.video_mime" :options="videoMimeOptions" placeholder="Любой из списка" />
          </Field>
          <Field label="Мин. длительность, с">
            <input v-model="form.video_minduration" class="input" type="number" min="0" placeholder="Любой из списка" />
          </Field>
          <Field label="Макс. длительность, с">
            <input v-model="form.video_maxduration" class="input" type="number" min="0" placeholder="Любой из списка" />
          </Field>
          <Field label="Placement">
            <SelectField v-model="form.video_placement" :options="videoPlacementOptions" placeholder="Любой из списка" />
          </Field>
          <Field label="Linearity">
            <SelectField v-model="form.video_linearity" :options="videoLinearOptions" placeholder="Любой из списка" />
          </Field>
          <Field label="Start delay">
            <input v-model="form.video_startdelay" class="input" placeholder="Любой из списка" />
          </Field>
          <Field label="Skip">
            <SelectField v-model="form.video_skip" :options="videoSkipOptions" placeholder="Любой из списка" />
          </Field>
        </div>
      </template>

      <template v-else-if="selectedAuction?.format === 'native'">
        <h2 class="font-display text-lg">Native</h2>
        <div class="grid items-end gap-4 md:grid-cols-2">
          <Field label="Context">
            <SelectField v-model="form.native_context" :options="nativeContextOptions" placeholder="Любой из списка" />
          </Field>
          <Field label="Placement type">
            <SelectField v-model="form.native_plcmttype" :options="nativePlcmtOptions" placeholder="Любой из списка" />
          </Field>
        </div>
      </template>

      <div class="space-y-2">
        <div class="flex flex-wrap items-end justify-between gap-2">
          <h2 class="font-display text-lg">Bid request</h2>
          <button type="button" class="btn btn-ghost" :disabled="running || !form.bid_request.trim()" @click="formatBidRequest">
            Форматировать
          </button>
        </div>
        <Field label="Тело запроса" hint="Пусто — тело собирается из полей. Заполненный JSON уходит как есть, поля выше не подмешиваются.">
          <textarea
            v-model="form.bid_request"
            class="input min-h-56 font-mono text-xs"
            spellcheck="false"
            placeholder='{"id":"1","imp":[{"id":"1","bidfloor":0.5,"banner":{"w":300,"h":250}}],"site":{"id":"site","domain":"example.com"}}'
          />
        </Field>
      </div>
    </section>

    <p v-if="error" class="text-sm text-red-300">{{ error }}</p>

    <template v-if="result">
      <section class="grid gap-6 lg:grid-cols-2">
        <article class="card space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="font-display text-xl">Победитель</h2>
            <span class="font-mono text-xs text-white/45">{{ result.duration_ms.toFixed(2) }} мс</span>
          </div>
          <template v-if="result.winner && winningBid">
            <p class="text-base font-semibold text-emerald-100">
              <router-link :to="`/campaigns/${result.winner.id}`" class="hover:text-pink-200">{{ titleOf(result.winner.title) }}</router-link>
            </p>
            <div class="flex flex-wrap items-baseline gap-4 text-sm text-white/80">
              <span>{{ bidRate(result.winner) }}</span>
              <span v-if="winnerChance != null" class="font-semibold text-pink-200">шанс {{ percent(winnerChance) }}</span>
              <span>
                ставка (CPM, $) в ответе {{ money(winningBid.price ?? result.winner.price) }}
                <template v-if="result.auction.is_fixed_price"> · фикс. floor {{ money(result.auction.floor_price) }}</template>
              </span>
              <span v-if="result.winner.creative_id" class="font-mono">креатив {{ result.winner.creative_id }}</span>
            </div>
            <p v-if="result.auction.is_fixed_price" class="text-xs text-white/45">
              У аукциона включена фиксированная ставка (CPM, $): в ответе уходит floor, а не ставка (CPM, $) кампании. У кампаний, прошедших порог, шансы равные.
            </p>
            <AdPreview :format="result.auction.format" :bid="winningBid" />
          </template>
          <EmptyNote v-else>Аукцион вернул 204 No Content (ставки нет).</EmptyNote>
        </article>

        <article class="card space-y-3">
          <h2 class="font-display text-xl">Параметры запроса</h2>
          <dl class="grid gap-2 text-sm">
            <div v-for="item in result.applied_params" :key="item.key" class="flex flex-wrap justify-between gap-2 border-b border-white/5 py-1.5">
              <dt class="text-white/50">{{ item.label }}</dt>
              <dd class="text-right">
                <span class="text-white">{{ item.value || '—' }}</span>
                <span class="ml-2 text-[11px] uppercase tracking-wide text-white/35">{{ item.origin }}</span>
              </dd>
            </div>
          </dl>
        </article>
      </section>

      <section class="card space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 class="font-display text-xl">Тело запроса</h2>
          <button type="button" class="btn btn-ghost" :disabled="running" @click="fillBidRequest">В поле Bid request</button>
        </div>
        <pre class="max-h-96 overflow-auto whitespace-pre-wrap break-all rounded-2xl border border-white/8 bg-input p-3 font-mono text-[11px] text-white/70">{{ sentRequest }}</pre>
      </section>

      <section v-if="result.budgets?.length" class="card space-y-4">
        <h2 class="font-display text-xl">Лимиты</h2>
        <p class="text-sm text-white/45">Тест занимает лимит как ставка: «на удержании», не «произошло». nurl и клики не шлёт. Через несколько секунд удержание снимается само.</p>
        <div class="grid gap-6 lg:grid-cols-2">
          <BudgetUsage v-for="item in result.budgets" :key="item.campaign_id" :snapshot="item" named />
        </div>
      </section>

      <section class="card space-y-4">
        <h2 class="font-display text-xl">Шансы кампаний</h2>
        <p v-if="result.auction.is_fixed_price" class="text-sm text-white/45">На фиксированной ставке (CPM, $) шансы равные среди тех, кто прошёл floor.</p>
        <p v-else class="text-sm text-white/45">Вес — доля CPM среди тех, кто прошёл floor. Кто платит больше, выпадает чаще.</p>
        <ul v-if="chanceRows.length" class="space-y-3">
          <li v-for="item in chanceRows" :key="item.bit_id" class="space-y-1">
            <div class="flex flex-wrap items-baseline justify-between gap-2 text-sm">
              <router-link :to="`/campaigns/${item.campaign_id}`" class="hover:text-pink-200">{{ titleOf(item.title) }}</router-link>
              <span class="font-mono text-base font-semibold text-pink-200">{{ percent(item.chance) }}</span>
            </div>
            <p class="text-xs text-white/45">{{ bidRate(item) }}</p>
            <div class="h-1.5 overflow-hidden rounded-full bg-white/10">
              <div class="h-full rounded-full bg-pink-400" :style="{ width: percent(item.chance) }" />
            </div>
          </li>
        </ul>
        <EmptyNote v-else>До шага «Выпадение кампании» никто не дошёл — процентов нет.</EmptyNote>
      </section>

      <section class="card space-y-4">
        <h2 class="font-display text-xl">Воронка аукциона</h2>
        <ol class="space-y-3">
          <li v-for="step in result.steps" :key="step.code" class="rounded-2xl border p-3" :class="stepClass(step)">
            <div class="flex flex-wrap items-baseline justify-between gap-2">
              <p class="font-medium">{{ step.title }}</p>
              <p class="text-xs text-white/55">{{ step.before_count }} → {{ step.after_count }} · отвал {{ step.dropped_count }}</p>
            </div>
            <p v-if="step.reason" class="mt-1 text-sm text-white/70">{{ step.reason }}</p>
            <ul v-if="step.chances?.length" class="mt-3 divide-y divide-white/10 rounded-xl border border-white/10">
              <li v-for="item in step.chances" :key="`${step.code}-chance-${item.bit_id}`" class="flex items-center justify-between gap-3 px-3 py-2 text-sm">
                <router-link v-if="item.campaign_id" :to="`/campaigns/${item.campaign_id}`" class="hover:text-pink-200">{{ titleOf(item.title) }}</router-link>
                <span v-else>{{ titleOf(item.title) }}</span>
                <span class="shrink-0 text-right text-sm text-white/70">{{ bidRate(item) }} · <span class="font-mono text-base font-semibold text-pink-200">{{ percent(item.chance) }}</span></span>
              </li>
            </ul>
            <ul v-if="step.dropped?.length && !step.chances?.length" class="mt-2 space-y-1 text-xs text-white/65">
              <li v-for="drop in step.dropped" :key="`${step.code}-${drop.bit_id}`">
                <router-link v-if="drop.campaign_id" :to="`/campaigns/${drop.campaign_id}`" class="text-pink-200 hover:text-white">{{ titleOf(drop.title) }}</router-link>
                <span v-else>{{ titleOf(drop.title) }}</span>
                <span class="text-white/40"> · {{ bidRate(drop) }}</span>
                — {{ drop.reason }}
              </li>
            </ul>
          </li>
        </ol>
      </section>

      <section class="grid gap-6 lg:grid-cols-2">
        <article class="card space-y-3">
          <h2 class="font-display text-xl">Прошедшие претенденты</h2>
          <ul v-if="result.passed_campaigns?.length" class="space-y-2 text-sm">
            <li v-for="item in result.passed_campaigns" :key="item.bit_id" class="flex justify-between gap-3">
              <router-link :to="`/campaigns/${item.campaign_id}`" class="hover:text-pink-200">{{ titleOf(item.title) }}</router-link>
              <span class="text-white/55">{{ bidRate(item) }}<template v-if="chanceOf(item.bit_id) != null"> · {{ percent(chanceOf(item.bit_id)!) }}</template></span>
            </li>
          </ul>
          <EmptyNote v-else>Никто не дошёл до выбора победителя.</EmptyNote>
        </article>
        <article class="card space-y-3">
          <h2 class="font-display text-xl">Отвалившиеся кампании</h2>
          <ul v-if="result.dropped_campaigns?.length" class="space-y-2 text-sm">
            <li v-for="item in result.dropped_campaigns" :key="`${item.step_code}-${item.bit_id}`">
              <div class="flex flex-wrap justify-between gap-2">
                <router-link v-if="item.campaign_id" :to="`/campaigns/${item.campaign_id}`" class="hover:text-pink-200">{{ titleOf(item.title) }}</router-link>
                <span v-else>{{ titleOf(item.title) }}</span>
                <span class="text-xs text-white/45">{{ item.step_title }}</span>
              </div>
              <p class="text-xs text-white/55">{{ item.reason }}</p>
            </li>
          </ul>
          <EmptyNote v-else>Отвалов нет.</EmptyNote>
        </article>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import axios from 'axios'
import { useToast } from 'vue-toast-notification'
import { allPages, demand } from '@/api/demand'
import type { Auction, AuctionTestResult, AuctionTestStep, Source, TargetListItem, TargetLists } from '@/api/types'
import {
  AD_POSITIONS,
  FORMAT_LABEL,
  IAB_BANNER_SIZES,
  STATUS_LABEL,
  TARGET_DIMENSIONS,
  VIDEO_LINEAR,
  VIDEO_PLACEMENTS,
  adSizeKey,
  targetOptionLabel,
  money,
  titleOf,
} from '@/catalog'
import AdPreview from '@/components/campaign/AdPreview.vue'
import BudgetUsage from '@/components/campaign/BudgetUsage.vue'
import CategorySelect from '@/components/CategorySelect.vue'
import EmptyNote from '@/components/EmptyNote.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import SelectField from '@/components/SelectField.vue'

const DISPLAY_MIMES = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']
const VIDEO_MIMES = ['video/mp4', 'video/webm']

const toast = useToast()
const running = ref(false)
const error = ref('')
const auctions = ref<Auction[]>([])
const sources = ref<Source[]>([])
const lists = ref<TargetLists | null>(null)
const result = ref<AuctionTestResult | null>(null)

type FormState = {
  auction_id: string
  source_id: string
  bidfloor: string
  ip: string
  site_id: string
  spot_id: string
  domain: string
  country_id: string
  isp_id: string
  carrier_id: string
  os_id: string
  client_id: string
  client_version_id: string
  device_model_id: string
  device_lang_id: string
  device_type: string
  is_mobile_network: string
  is_ipv6: string
  is_in_app: string
  bundle: string
  categories: string[]
  bcat: string[]
  badv: string
  pos: string
  banner_size: string
  banner_mime: string
  banner_no_iframe: string
  video_mime: string
  video_minduration: string
  video_maxduration: string
  video_placement: string
  video_linearity: string
  video_startdelay: string
  video_skip: string
  native_context: string
  native_plcmttype: string
  bid_request: string
}

function emptyForm(): FormState {
  return {
    auction_id: '',
    source_id: '',
    bidfloor: '',
    ip: '',
    site_id: '',
    spot_id: '',
    domain: '',
    country_id: '',
    isp_id: '',
    carrier_id: '',
    os_id: '',
    client_id: '',
    client_version_id: '',
    device_model_id: '',
    device_lang_id: '',
    device_type: '',
    is_mobile_network: '',
    is_ipv6: '',
    is_in_app: '',
    bundle: '',
    categories: [],
    bcat: [],
    badv: '',
    pos: '',
    banner_size: '',
    banner_mime: '',
    banner_no_iframe: '',
    video_mime: '',
    video_minduration: '',
    video_maxduration: '',
    video_placement: '',
    video_linearity: '',
    video_startdelay: '',
    video_skip: '',
    native_context: '',
    native_plcmttype: '',
    bid_request: '',
  }
}

const form = reactive<FormState>(emptyForm())

const selectedAuction = computed(() => auctions.value.find((item) => item.id === form.auction_id) || null)
const showsPosition = computed(() => {
  const format = selectedAuction.value?.format
  return format === 'display' || format === 'video' || format === 'native'
})
function labeledIds(items: { id: number; name: string }[]) {
  return items.map((item) => ({ value: String(item.id), title: targetOptionLabel(item) }))
}
const positionOptions = labeledIds(AD_POSITIONS)

const auctionOptions = computed(() =>
  auctions.value.map((item) => ({
    value: item.id,
    title: `${titleOf(item.title)} · ${FORMAT_LABEL[item.format]} · ${STATUS_LABEL[item.status]} · floor ${money(item.floor_price)}`,
  })),
)
const sourceOptions = computed(() =>
  sources.value.map((item) => ({ value: item.id, title: `${item.name} · ${item.source_id}` })),
)
const inAppOptions = [
  { value: '1', title: targetOptionLabel({ id: 1, name: 'In-app' }) },
  { value: '0', title: targetOptionLabel({ id: 0, name: 'In-web' }) },
]
const bannerSizeOptions = IAB_BANNER_SIZES.map((size) => ({
  value: adSizeKey(size),
  title: `${size.w}×${size.h} · ${size.name}`,
}))
const displayMimeOptions = DISPLAY_MIMES.map((mime) => ({ value: mime, title: mime }))
const iframeOptions = [
  { value: 'true', title: 'Запретить iframe' },
  { value: 'false', title: 'Разрешить iframe' },
]
const videoMimeOptions = VIDEO_MIMES.map((mime) => ({ value: mime, title: mime }))
const videoPlacementOptions = labeledIds(VIDEO_PLACEMENTS)
const videoLinearOptions = labeledIds(VIDEO_LINEAR)
const videoSkipOptions = [
  { value: '1', title: 'Разрешён' },
  { value: '0', title: 'Запрещён' },
]
const nativeContext = computed(() => TARGET_DIMENSIONS.find((item) => item.key === 'context')?.options || [])
const nativePlcmt = computed(() => TARGET_DIMENSIONS.find((item) => item.key === 'plcmttype')?.options || [])
const nativeContextOptions = computed(() => labeledIds(nativeContext.value))
const nativePlcmtOptions = computed(() => labeledIds(nativePlcmt.value))
const dictFields = computed(() => {
  const dict = lists.value
  const from = (rows: TargetListItem[] | undefined) => rows || []
  type DictKey =
    | 'country_id'
    | 'isp_id'
    | 'carrier_id'
    | 'os_id'
    | 'client_id'
    | 'client_version_id'
    | 'device_model_id'
    | 'device_lang_id'
    | 'device_type'
    | 'is_mobile_network'
    | 'is_ipv6'
  const dim = (key: DictKey, label: string, options: { id: number; name: string }[]) => ({ key, label, options })
  return [
    dim('country_id', 'Страна', from(dict?.country)),
    dim('isp_id', 'ISP', from(dict?.isp)),
    dim('carrier_id', 'Оператор', from(dict?.carrier)),
    dim('os_id', 'ОС', from(dict?.os)),
    dim('client_id', 'Браузер', from(dict?.client)),
    dim('client_version_id', 'Версия браузера', from(dict?.client_version)),
    dim('device_model_id', 'Модель', from(dict?.device_model)),
    dim('device_lang_id', 'Язык', from(dict?.device_lang)),
    dim('device_type', 'Тип устройства', TARGET_DIMENSIONS.find((item) => item.key === 'device_type')?.options || []),
    dim('is_mobile_network', 'Тип сети', [
      { id: 1, name: 'Мобильная сеть' },
      { id: 0, name: 'Wi‑Fi или провод' },
    ]),
    dim('is_ipv6', 'IPv6', [
      { id: 1, name: 'IPv6' },
      { id: 0, name: 'IPv4' },
    ]),
  ]
})

const winningBid = computed(() => result.value?.winner?.bid_response?.seatbid?.[0]?.bid?.[0] ?? null)
const sentRequest = computed(() => {
  if (!result.value?.bid_request) return '—'
  return JSON.stringify(result.value.bid_request, null, 2)
})
const chanceRows = computed(() => [...(result.value?.chances || [])].sort((a, b) => b.chance - a.chance))
const winnerChance = computed(() => {
  const id = result.value?.winner?.id
  if (!id) return null
  const row = (result.value?.chances || []).find((item) => item.campaign_id === id)
  return row ? row.chance : null
})

function chanceOf(bitId: number): number | null {
  const row = (result.value?.chances || []).find((item) => item.bit_id === bitId)
  return row ? row.chance : null
}

function percent(share: number): string {
  return `${(share * 100).toFixed(1)}%`
}

function bidRate(item: { cpm?: number; bid_cpm?: number }) {
  const card = Number(item.cpm)
  const bid = item.bid_cpm
  if (bid == null || !Number.isFinite(Number(bid)) || Number(bid) === card) return money(card)
  return `${money(bid)} · CPM ${money(card)}`
}

function stepClass(step: AuctionTestStep) {
  if (step.stopped_auction) return 'border-red-400/30 bg-red-400/10'
  if ((step.dropped?.length || 0) > 0) return 'border-amber-400/25 bg-amber-400/5'
  return 'border-white/10 bg-white/5'
}

function num(raw: string): number | undefined {
  if (!raw) return undefined
  const value = Number(raw)
  return Number.isFinite(value) ? value : undefined
}

function bool01(raw: string): boolean | undefined {
  if (raw === '1' || raw === 'true') return true
  if (raw === '0' || raw === 'false') return false
  return undefined
}

function payload(): Record<string, unknown> {
  const body: Record<string, unknown> = {}
  const set = (key: string, value: unknown) => {
    if (value === undefined || value === '' || value === null) return
    body[key] = value
  }
  set('source_id', form.source_id)
  set('bidfloor', num(form.bidfloor))
  set('ip', form.ip.trim())
  set('site_id', form.site_id.trim())
  set('spot_id', form.spot_id.trim())
  set('domain', form.domain.trim())
  set('country_id', num(form.country_id))
  set('isp_id', num(form.isp_id))
  set('carrier_id', num(form.carrier_id))
  set('os_id', num(form.os_id))
  set('client_id', num(form.client_id))
  set('client_version_id', num(form.client_version_id))
  set('device_model_id', num(form.device_model_id))
  set('device_lang_id', num(form.device_lang_id))
  set('device_type', num(form.device_type))
  set('is_mobile_network', bool01(form.is_mobile_network))
  set('is_ipv6', bool01(form.is_ipv6))
  set('is_in_app', bool01(form.is_in_app))
  if (form.is_in_app === '1') set('bundle', form.bundle.trim())
  if (form.categories.length) body.categories = form.categories
  if (form.bcat.length) body.bcat = form.bcat
  const badv = form.badv.split(',').map((item) => item.trim()).filter(Boolean)
  if (badv.length) body.badv = badv
  if (showsPosition.value) set('pos', num(form.pos))
  if (form.banner_size) {
    const [w, h] = form.banner_size.split('x').map(Number)
    if (w && h) {
      body.banner_w = w
      body.banner_h = h
    }
  }
  set('banner_mime', form.banner_mime)
  set('banner_no_iframe', bool01(form.banner_no_iframe))
  if (form.video_mime) body.video_mimes = [form.video_mime]
  set('video_minduration', num(form.video_minduration))
  set('video_maxduration', num(form.video_maxduration))
  set('video_placement', num(form.video_placement))
  set('video_linearity', num(form.video_linearity))
  set('video_startdelay', num(form.video_startdelay))
  set('video_skip', num(form.video_skip))
  set('native_context', num(form.native_context))
  set('native_plcmttype', num(form.native_plcmttype))
  return body
}

function parsedBidRequest(): Record<string, unknown> | null {
  const raw = form.bid_request.trim()
  if (!raw) return null
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    throw new Error('Bid request не JSON.')
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new Error('Bid request должен быть JSON-объектом.')
  }
  return parsed as Record<string, unknown>
}

function formatBidRequest() {
  try {
    const parsed = parsedBidRequest()
    if (!parsed) return
    form.bid_request = JSON.stringify(parsed, null, 2)
    error.value = ''
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Bid request не JSON.'
  }
}

function fillBidRequest() {
  if (!result.value?.bid_request) return
  form.bid_request = JSON.stringify(result.value.bid_request, null, 2)
}

function requestBody(): Record<string, unknown> {
  const bid = parsedBidRequest()
  if (bid) return { bid_request: bid }
  return payload()
}

function apiError(err: unknown): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as { error?: string } | undefined
    if (data?.error) return String(data.error)
  }
  return 'Не удалось запустить тест аукциона.'
}

function resetForm() {
  const auctionId = form.auction_id
  Object.assign(form, emptyForm(), { auction_id: auctionId })
}

async function runTest() {
  if (!form.auction_id) return
  let body: Record<string, unknown>
  try {
    body = requestBody()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Bid request не JSON.'
    result.value = null
    toast.error(error.value, { position: 'top-right' })
    return
  }
  running.value = true
  error.value = ''
  try {
    result.value = await demand.auctions.test(form.auction_id, body)
    toast.success(result.value.winner ? 'Победитель подобран' : 'Ставки нет (204)', { position: 'top-right' })
  } catch (err) {
    error.value = apiError(err)
    result.value = null
  } finally {
    running.value = false
  }
}

onMounted(async () => {
  const [auctionRows, sourceRows, targetRows] = await Promise.all([
    allPages((page) => demand.auctions.list(page, 200)),
    demand.sources.list(),
    demand.targetLists.list(),
  ])
  auctions.value = auctionRows
  sources.value = sourceRows
  lists.value = targetRows
})
</script>
