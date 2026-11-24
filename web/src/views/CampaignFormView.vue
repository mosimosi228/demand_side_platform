<template>
  <div class="mx-auto max-w-3xl">
    <PageHeader kicker="Кампания" :title="editing ? 'Кампания' : 'Новая кампания'" subtitle="Объявления, ставка и кому их показывать.">
      <router-link to="/campaigns" class="btn btn-ghost">К списку</router-link>
    </PageHeader>
    <form class="card grid gap-4" @submit.prevent="submit">
      <Field label="Название">
        <input v-model="form.title" class="input" maxlength="255" />
      </Field>
      <div class="grid items-end gap-4 sm:grid-cols-2">
        <Field label="Формат">
          <select v-model="form.format" class="input" required>
            <option v-for="item in FORMATS" :key="item" :value="item">{{ FORMAT_LABEL[item] }}</option>
          </select>
        </Field>
        <Field label="Статус" :hint="statusHint">
          <select v-model="form.status" class="input" required :disabled="statusLocked">
            <option v-for="item in statusOptions" :key="item" :value="item">{{ STATUS_LABEL[item] }}</option>
          </select>
        </Field>
        <Field v-if="canAssign" label="Владелец" hint="Кому принадлежит кампания.">
          <select v-model="form.owner_id" class="input" required>
            <option v-for="person in people" :key="person.id" :value="person.id">{{ person.email || person.username }}</option>
          </select>
        </Field>
        <Field label="Оплата">
          <select v-model="form.payment_model" class="input" required>
            <option v-for="item in PAYMENTS" :key="item" :value="item">{{ PAYMENT_LABEL[item] }}</option>
          </select>
        </Field>
        <Field label="Ротация креативов">
          <select v-model="form.creative_rotation_type" class="input" required>
            <option v-for="item in ROTATIONS" :key="item" :value="item">{{ ROTATION_LABEL[item] }}</option>
          </select>
        </Field>
        <Field label="Ставка (CPM, $)" hint="Кампании ниже max(floor аукциона, bidfloor) не участвуют. Побеждает максимальный CPM.">
          <input v-model.number="form.cpm" class="input" type="number" min="0" step="0.001" required />
        </Field>
      </div>
      <Field label="Категории">
        <CategorySelect v-model="form.categories" />
      </Field>
      <div class="flex justify-end">
        <button class="btn btn-primary" :disabled="busy">{{ busy ? 'Сохранение…' : editing ? 'Сохранить' : 'Создать' }}</button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'vue-toast-notification'
import { allowed, currentMe } from '@/api/access'
import { demand } from '@/api/demand'
import type { Format, PaymentModel, Person, Rotation, Status } from '@/api/types'
import { FORMAT_LABEL, FORMATS, PAYMENT_LABEL, PAYMENTS, ROTATION_LABEL, ROTATIONS, STATUS_LABEL, statusChoices, statusFieldLocked } from '@/catalog'
import CategorySelect from '@/components/CategorySelect.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const busy = ref(false)
const people = ref<Person[]>([])
const savedStatus = ref<Status>('moderated')
const editing = computed(() => route.name == null && Boolean(route.params.id) && route.path.endsWith('/edit'))
const canAssign = computed(() => allowed('campaign.update_all'))
const canModerate = computed(() => allowed('campaign.moderate_status'))
const statusOptions = computed(() => statusChoices(editing.value ? savedStatus.value : '', canModerate.value, !editing.value))
const statusLocked = computed(() => statusFieldLocked(editing.value ? savedStatus.value : '', canModerate.value, !editing.value))
const statusHint = computed(() => {
  if (!editing.value) return 'Новая кампания уходит на модерацию.'
  if (canModerate.value) return ''
  if (savedStatus.value === 'active' || savedStatus.value === 'inactive') return 'Включить или выключить. На модерацию не отправляет.'
  return 'Сохранение отправит на модерацию.'
})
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

const body = () => ({
  title: form.title.trim(),
  format: form.format,
  status: form.status,
  payment_model: form.payment_model,
  creative_rotation_type: form.creative_rotation_type,
  cpm: Number.isFinite(form.cpm) && form.cpm >= 0 ? form.cpm : 0,
  categories: form.categories,
  ...(canAssign.value ? { owner_id: form.owner_id } : {}),
})

async function submit() {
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
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  if (canAssign.value) people.value = await demand.users.list()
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
