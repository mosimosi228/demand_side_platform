<template>
  <div class="space-y-3">
    <div v-if="named" class="flex flex-wrap items-baseline justify-between gap-2">
      <router-link :to="`/campaigns/${snapshot.campaign_id}`" class="hover:text-pink-200">{{ titleOf(snapshot.title) }}</router-link>
      <span v-if="snapshot.stopped" class="text-xs uppercase tracking-wide text-amber-200">остановлена</span>
    </div>
    <ul v-if="snapshot.counters?.length" class="space-y-3">
      <li v-for="item in snapshot.counters" :key="item.kind" class="space-y-1">
        <div class="flex flex-wrap items-baseline justify-between gap-2 text-sm">
          <span class="text-white/70">{{ LIMIT_LABEL[item.kind] }}</span>
          <span class="font-mono text-white">{{ limitUsageLine(item.kind, item.used, item.held) }}</span>
        </div>
        <div class="h-1.5 overflow-hidden rounded-full bg-white/10">
          <div class="h-full rounded-full bg-pink-400" :style="{ width: bar(item.used + item.held, item.cap) }" />
        </div>
      </li>
    </ul>
    <p v-else class="text-sm text-white/45">Лимиты не заданы.</p>
  </div>
</template>

<script setup lang="ts">
import type { BudgetSnapshot } from '@/api/types'
import { LIMIT_LABEL, limitUsageLine, titleOf } from '@/catalog'

withDefaults(defineProps<{ snapshot: BudgetSnapshot; named?: boolean }>(), { named: false })

function bar(taken: number, cap: number): string {
  if (cap <= 0) return taken > 0 ? '100%' : '0%'
  return `${Math.min(100, Math.max(0, (taken / cap) * 100))}%`
}
</script>
