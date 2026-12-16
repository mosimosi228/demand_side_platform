<template>
  <form class="grid gap-4" @submit.prevent="save">
    <div class="flex justify-end">
      <button class="btn btn-primary" :disabled="busy">Сохранить</button>
    </div>
    <div class="card grid gap-4">
      <p class="text-sm text-white/45">Пустой спот — ставка (CPM, $) всей площадки. Ставка (CPM, $) этой же площадки с заполненным спотом важнее.</p>
      <div v-for="(row, index) in rows" :key="index" class="grid items-end gap-3 sm:grid-cols-[1fr_1fr_8rem_auto]">
        <Field label="Площадка">
          <input v-model="row.site_id" class="input" placeholder="ID площадки" required />
        </Field>
        <Field label="Спот">
          <input v-model="row.spot_id" class="input" placeholder="ID спота" />
        </Field>
        <Field label="Ставка (CPM, $)">
          <input v-model.number="row.price" class="input" type="number" min="0.001" step="0.0001" placeholder="0.0010" required />
        </Field>
        <button type="button" class="btn btn-ghost" @click="rows.splice(index, 1)">Убрать</button>
      </div>
      <button type="button" class="btn btn-ghost justify-self-start" @click="rows.push({ site_id: '', spot_id: '', price: 0 })">+ Строка</button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import { bidStepError } from '@/catalog'
import type { CampaignPrice } from '@/api/types'
import Field from '@/components/Field.vue'

const props = defineProps<{ campaignId: string }>()
const toast = useToast()
const busy = ref(false)
const rows = ref<CampaignPrice[]>([])

onMounted(load)

async function load() {
  try {
    const saved = await demand.campaigns.prices(props.campaignId)
    rows.value = saved.map((row) => ({ ...row }))
  } catch {
    rows.value = []
  }
}

async function save() {
  for (const row of rows.value) {
    const message = bidStepError(row.price)
    if (message) {
      toast.error(message, { position: 'top-right' })
      return
    }
  }
  busy.value = true
  try {
    const saved = await demand.campaigns.savePrices(
      props.campaignId,
      rows.value.map((row) => ({
        site_id: row.site_id.trim(),
        spot_id: row.spot_id.trim(),
        price: row.price,
      })),
    )
    rows.value = saved.map((row) => ({ ...row }))
    toast.success('Ставки (CPM, $) сохранены', { position: 'top-right' })
  } catch {
    // Тост об ошибке показывает клиент API.
  } finally {
    busy.value = false
  }
}
</script>
