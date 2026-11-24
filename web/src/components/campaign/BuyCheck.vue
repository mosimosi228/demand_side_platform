<template>
  <div ref="root" class="relative" @click.stop>
    <button type="button" class="btn btn-ghost btn-icon" title="Проверить покупку" aria-label="Проверить покупку" @click="toggle">
      <ShieldCheckIcon class="h-4 w-4" />
    </button>
    <Teleport to="body">
      <div
        v-if="open"
        class="fixed z-50 w-72 rounded-2xl border border-white/10 bg-[#16132c] p-3 text-left shadow-xl"
        :style="{ top: `${place.top}px`, left: `${place.left}px` }"
        @click.stop
      >
        <p v-if="loading" class="text-sm text-white/45">Проверка…</p>
        <p v-else-if="error" class="text-sm text-red-300">{{ error }}</p>
        <template v-else-if="result">
          <p class="text-sm font-medium" :class="result.can_buy ? 'text-emerald-300' : 'text-red-300'">
            {{ result.can_buy ? 'Может выкупать' : 'Не может выкупать' }}
          </p>
          <ul class="mt-2 space-y-1 text-sm">
            <li v-for="check in result.checks" :key="check.code" :class="check.ok ? 'text-emerald-300' : 'text-red-300'">{{ check.detail }}</li>
          </ul>
        </template>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, reactive, ref } from 'vue'
import { ShieldCheckIcon } from '@heroicons/vue/24/outline'
import { demand } from '@/api/demand'
import type { BuyCheck } from '@/api/types'

const props = defineProps<{ campaignId: string }>()

const root = ref<HTMLElement | null>(null)
const open = ref(false)
const loading = ref(false)
const error = ref('')
const result = ref<BuyCheck | null>(null)
const place = reactive({ top: 0, left: 0 })

function placePanel() {
  const rect = root.value?.getBoundingClientRect()
  if (!rect) return
  const width = 288
  let left = rect.right - width
  if (left < 8) left = 8
  let top = rect.bottom + 8
  if (top + 140 > window.innerHeight) top = Math.max(8, rect.top - 148)
  place.top = top
  place.left = left
}

function close() {
  open.value = false
}

async function toggle() {
  if (open.value) {
    close()
    return
  }
  open.value = true
  placePanel()
  loading.value = true
  error.value = ''
  result.value = null
  try {
    result.value = await demand.campaigns.buy(props.campaignId)
  } catch {
    error.value = 'Не удалось проверить'
  } finally {
    loading.value = false
    placePanel()
  }
}

function onDoc(event: MouseEvent) {
  if (!open.value) return
  const target = event.target
  if (target instanceof Node && root.value?.contains(target)) return
  close()
}

window.addEventListener('mousedown', onDoc)
window.addEventListener('scroll', close, true)
onBeforeUnmount(() => {
  window.removeEventListener('mousedown', onDoc)
  window.removeEventListener('scroll', close, true)
})
</script>
