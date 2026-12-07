<template>
  <div v-if="compact" class="space-y-2">
    <div v-for="cell in cells" :key="cell.label" class="flex items-baseline justify-between gap-3">
      <span class="text-[11px] font-semibold uppercase tracking-wider text-white/45">{{ cell.label }}</span>
      <span class="font-mono text-sm">{{ money(cell.value) }}</span>
    </div>
  </div>
  <div v-else class="grid gap-3 sm:grid-cols-3">
    <div v-for="cell in cells" :key="cell.label" class="card">
      <p class="text-[11px] font-semibold uppercase tracking-wider text-white/45">{{ cell.label }}</p>
      <p class="mt-1 font-mono text-2xl">{{ money(cell.value) }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { FinanceBalance } from '@/api/types'
import { money } from '@/catalog'
import { partsOf } from '@/ownBalance'
import { computed } from 'vue'

const props = defineProps<{ row: FinanceBalance | null; compact?: boolean }>()
const parts = computed(() => partsOf(props.row))
const cells = computed(() => [
  { label: 'На счёте', value: parts.value.total },
  { label: 'Свободно', value: parts.value.free },
  { label: 'Зарезервировано', value: parts.value.leased },
])
</script>
