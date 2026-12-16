<template>
  <div class="mx-auto max-w-3xl">
    <PageHeader kicker="Кампания" :title="editing ? 'Кампания' : 'Новая кампания'" subtitle="Объявления, ставка и кому их показывать.">
      <router-link to="/campaigns" class="btn btn-ghost">К списку</router-link>
    </PageHeader>
    <form class="grid gap-4" @submit.prevent="submit">
      <div class="flex justify-end">
        <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : editing ? 'Сохранить' : '+ Создать' }}</button>
      </div>
      <div class="card grid gap-4">
      <Field label="Название">
        <input v-model="form.title" class="input" maxlength="255" :placeholder="titlePlaceholder" />
      </Field>
      <div class="grid items-end gap-4 sm:grid-cols-2">
        <Field label="Формат">
          <SelectField v-model="form.format" :options="formatOptions" :allow-empty="false" :disabled="editing" />
        </Field>
        <Field label="Статус" :hint="statusHint">
          <SelectField v-model="form.status" :options="statusFieldOptions" :allow-empty="false" :disabled="statusLocked" />
        </Field>
        <Field v-if="canAssign" label="Владелец" hint="Кому принадлежит кампания.">
          <SelectField v-model="form.owner_id" :options="ownerOptions" :allow-empty="false" />
        </Field>
        <Field label="Оплата">
          <SelectField v-model="form.payment_model" :options="paymentOptions" :allow-empty="false" />
        </Field>
        <Field label="Ротация креативов">
          <SelectField v-model="form.creative_rotation_type" :options="rotationOptions" :allow-empty="false" />
        </Field>
        <Field label="Ставка (CPM, $)" hint="Минимум 0.0010 CPM, шаг 0.0001, и не ниже самого высокого floor уже привязанных аукционов. Победитель выпадает по доле ставки.">
          <input v-model.number="form.cpm" class="input" type="number" min="0.001" step="0.0001" required />
          <p v-if="cpmError" class="mt-1.5 text-sm text-red-300">{{ cpmError }}</p>
        </Field>
      </div>
      <Field label="Категории">
        <CategorySelect v-model="form.categories" />
      </Field>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import axios from 'axios'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { allowed, currentMe } from '@/api/access'
import { allPages, demand } from '@/api/demand'
import type { Campaign, Format, PaymentModel, Person, Rotation, Status } from '@/api/types'
import { FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, ROTATION_LABEL, ROTATIONS, STATUS_LABEL, bidStepError, campaignKind, placeByCreated, statusChoices, statusFieldLocked } from '@/catalog'
import CategorySelect from '@/components/CategorySelect.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import SelectField from '@/components/SelectField.vue'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const busy = ref(false)
const cpmError = ref('')
const people = ref<Person[]>([])
const savedStatus = ref<Status>('moderated')
const editing = computed(() => route.name == null && Boolean(route.params.id) && route.path.endsWith('/edit'))
const canAssign = computed(() => allowed('campaign.update_all'))
const canModerate = computed(() => allowed('campaign.moderate_status'))
const statusOptions = computed(() => statusChoices(editing.value ? savedStatus.value : '', canModerate.value, !editing.value))
const statusFieldOptions = computed(() => statusOptions.value.map((item) => ({ value: item, title: STATUS_LABEL[item] })))
const formatOptions = FORMATS.map((item) => ({ value: item, title: FORMAT_LABEL[item] }))
const paymentOptions = PAYMENTS.map((item) => ({ value: item, title: PAYMENT_LABEL[item] }))
const rotationOptions = ROTATIONS.map((item) => ({ value: item, title: ROTATION_LABEL[item] }))
const ownerOptions = computed(() => people.value.map((person) => ({ value: person.id, title: person.email || person.username })))
const statusLocked = computed(() => statusFieldLocked(editing.value ? savedStatus.value : '', canModerate.value, !editing.value))
const statusHint = computed(() => {
  if (!editing.value) return 'Новая кампания уходит на модерацию.'
  if (canModerate.value) return ''
  if (savedStatus.value === 'active' || savedStatus.value === 'inactive') return 'Включить или выключить. На модерацию не отправляет.'
  return 'Сохранение отправит на модерацию.'
})
const owned = ref<Campaign[]>([])
const preset = String(route.query.format || '')
const form = reactive({
  title: '',
  format: (FORMATS.includes(preset as Format) ? preset : 'display') as Format,
  status: 'moderated' as Status,
  payment_model: 'per_show' as PaymentModel,
  creative_rotation_type: 'weight' as Rotation,
  cpm: 0,
  categories: [] as string[],
  owner_id: currentMe().value?.id || '',
})
const titlePlaceholder = computed(() => `${campaignKind(form.format)} #${placeByCreated(owned.value)}`)

const body = () => ({
  title: form.title.trim(),
  format: form.format,
  status: form.status,
  payment_model: form.payment_model,
  creative_rotation_type: form.creative_rotation_type,
  cpm: form.cpm,
  categories: form.categories,
  ...(canAssign.value ? { owner_id: form.owner_id } : {}),
})

function saveError(err: unknown) {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as { error?: string } | undefined
    if (data?.error) return data.error
  }
  return 'Не удалось сохранить кампанию.'
}

async function submit() {
  cpmError.value = ''
  cpmError.value = bidStepError(form.cpm)
  if (cpmError.value) return
  busy.value = true
  try {
    if (editing.value) {
      const id = String(route.params.id)
      await demand.campaigns.update(id, body())
      toast.success('Кампания сохранена', { position: 'top-right' })
      router.push(`/campaigns/${id}`)
      return
    }
    const row = await demand.campaigns.create(body())
    toast.success('Кампания создана', { position: 'top-right' })
    router.push(`/campaigns/${row.id}`)
  } catch (err) {
    cpmError.value = saveError(err)
  } finally {
    busy.value = false
  }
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

onMounted(async () => {
  if (canAssign.value) people.value = await demand.users.list()
  await loadOwned(form.owner_id)
  if (!editing.value) return
  const row = await demand.campaigns.get(String(route.params.id))
  form.title = row.title || ''
  form.format = row.format
  savedStatus.value = row.status
  form.status = row.status
  form.owner_id = row.owner_id || form.owner_id
  form.payment_model = row.payment_model
  form.creative_rotation_type = row.creative_rotation_type
  form.cpm = row.cpm ?? 0
  form.categories = [...(row.categories || [])]
})
</script>
