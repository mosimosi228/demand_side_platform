<template>
  <div class="mx-auto max-w-3xl">
    <PageHeader kicker="Аукцион" title="Новый аукцион" subtitle="Слот инвентаря: кампании соревнуются за показ.">
      <router-link to="/" class="btn btn-ghost">К списку</router-link>
    </PageHeader>
    <form class="card grid gap-4" @submit.prevent="submit">
      <Field label="Название">
        <input v-model="form.title" class="input" maxlength="255" placeholder="Необязательно" />
      </Field>
      <Field v-if="admin" label="external_id">
        <input v-model="form.external_id" class="input" maxlength="36" />
      </Field>
      <div class="grid items-end gap-4 sm:grid-cols-2">
        <Field label="Формат">
          <select v-model="form.format" class="input" required>
            <option v-for="item in FORMATS" :key="item" :value="item">{{ FORMAT_LABEL[item] }}</option>
          </select>
        </Field>
        <Field label="Тип">
          <select v-model="form.type" class="input" required>
            <option v-for="item in AUCTION_TYPES" :key="item" :value="item">{{ TYPE_LABEL[item] }}</option>
          </select>
        </Field>
        <Field label="Статус">
          <select v-model="form.status" class="input" required>
            <option v-for="item in STATUSES" :key="item" :value="item">{{ STATUS_LABEL[item] }}</option>
          </select>
        </Field>
        <Field label="Оплата">
          <select v-model="form.payment_model" class="input" required>
            <option v-for="item in PAYMENTS" :key="item" :value="item">{{ PAYMENT_LABEL[item] }}</option>
          </select>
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
            Фиксированная цена
          </label>
          <label class="flex items-end gap-2 pb-2 text-sm text-white/80">
            <input v-model="form.is_private" class="chk" type="checkbox" />
            Приватный
          </label>
      </div>
      <Field label="Категории">
        <CategorySelect v-model="form.categories" />
      </Field>
      <div class="flex justify-end">
        <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : 'Создать' }}</button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { isAdmin } from '@/api/access'
import { demand } from '@/api/demand'
import { AUCTION_TYPES, FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, STATUS_LABEL, STATUSES, TYPE_LABEL } from '@/catalog'
import CategorySelect from '@/components/CategorySelect.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'

const router = useRouter()
const toast = useToast()
const admin = computed(() => isAdmin())
const busy = ref(false)
const form = reactive({
  title: '',
  external_id: '',
  format: 'display' as const,
  type: 'oa' as const,
  status: 'active' as const,
  payment_model: 'per_show' as const,
  floor_price: 0,
  is_fixed_price: false,
  rate_window: 60,
  rate_limit: 0,
  categories: [] as string[],
  is_private: false,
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
