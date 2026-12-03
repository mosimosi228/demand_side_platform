<template>
  <div class="mx-auto max-w-3xl">
    <PageHeader kicker="Аукцион" title="Новый аукцион" subtitle="Слот инвентаря: кампании соревнуются за показ.">
      <router-link to="/" class="btn btn-ghost">К списку</router-link>
    </PageHeader>
    <form class="grid gap-4" @submit.prevent="submit">
      <div class="flex justify-end">
        <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : '+ Создать' }}</button>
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
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { isAdmin } from '@/api/access'
import { allPages, demand } from '@/api/demand'
import type { Auction, AuctionKind, Format, PaymentModel, Status } from '@/api/types'
import { AUCTION_TYPES, FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, STATUS_LABEL, STATUSES, TYPE_LABEL, auctionDefaultTitle, placeByCreated } from '@/catalog'
import CategorySelect from '@/components/CategorySelect.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import SelectField from '@/components/SelectField.vue'

const formatOptions = FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))
const typeOptions = AUCTION_TYPES.map((item) => ({ value: item, title: TYPE_LABEL[item] }))
const statusFieldOptions = STATUSES.map((item) => ({ value: item, title: STATUS_LABEL[item] }))
const paymentOptions = PAYMENTS.map((item) => ({ value: item, title: PAYMENT_LABEL[item] }))

const router = useRouter()
const toast = useToast()
const admin = computed(() => isAdmin())
const busy = ref(false)
const siblings = ref<Auction[]>([])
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
const titlePlaceholder = computed(() => auctionDefaultTitle(form.format, placeByCreated(siblings.value)))

onMounted(async () => {
  siblings.value = await allPages((page) => demand.auctions.list(page, 200))
})

async function submit() {
  busy.value = true
  try {
    const row = await demand.auctions.create({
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
    toast.success('Аукцион создан', { position: 'top-right' })
    router.push(`/auctions/${row.id}`)
  } finally {
    busy.value = false
  }
}
</script>
