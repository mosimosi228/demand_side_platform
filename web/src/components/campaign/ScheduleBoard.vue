<template>
  <form class="grid w-full gap-4" @submit.prevent="save">
    <div class="flex items-start justify-between gap-4">
      <div>
        <h2 class="font-display text-xl">Расписание</h2>
        <p class="mt-1 text-sm text-white/45">Кампания покупает трафик только в отмеченные часы своего пояса. В закрытый час показа нет.</p>
      </div>
      <button class="btn btn-primary shrink-0" :disabled="busy">Сохранить</button>
    </div>
    <div class="card">
      <WeekHours v-model="hours" :timezone="timezone" />
    </div>
  </form>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useToast } from 'vue-toast-notification'
import { demand } from '@/api/demand'
import WeekHours from '@/components/campaign/WeekHours.vue'
import { setAll } from '@/campaign/weekHours'

const props = defineProps<{ campaignId: string }>()
const toast = useToast()
const busy = ref(false)
const hours = ref(setAll(true))
const timezone = ref('')

onMounted(load)

async function load() {
  try {
    const schedule = await demand.campaigns.schedule(props.campaignId)
    hours.value = schedule.hours || setAll(true)
    timezone.value = schedule.timezone
  } catch {
    hours.value = setAll(true)
  }
}

async function save() {
  if (!/^[01]{168}$/.test(hours.value)) {
    toast.error('Расписание: нужно 168 часов', { position: 'top-right' })
    return
  }
  busy.value = true
  try {
    const saved = await demand.campaigns.saveSchedule(props.campaignId, hours.value)
    hours.value = saved.hours || hours.value
    timezone.value = saved.timezone || timezone.value
    toast.success('Расписание сохранено', { position: 'top-right' })
  } catch {
    toast.error('Не удалось сохранить', { position: 'top-right' })
  } finally {
    busy.value = false
  }
}
</script>
