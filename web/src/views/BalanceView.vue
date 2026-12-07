<template>
  <div>
    <PageHeader title="Баланс" subtitle="Деньги на счёте." />
    <BalanceFigures v-if="balance" class="mb-4" :row="balance" />
    <DataTable
      :client="api"
      data-url="/finance/transactions"
      :columns="columns"
      row-key="id"
      empty-text="Проводок пока нет"
    >
      <template #created_at="{ item }">
        <span class="text-xs text-white/70">{{ formatDate((item as FinanceTx).created_at) }}</span>
      </template>
      <template #kind="{ item }">{{ kindLabel((item as FinanceTx).kind) }}</template>
      <template #amount="{ item }">
        <span class="font-mono">{{ money(Number((item as FinanceTx).amount)) }}</span>
      </template>
      <template #campaigns="{ item }">
        <span v-if="!(item as FinanceTx).campaigns?.length" class="text-white/35">—</span>
        <template v-else>
          <span v-for="line in (item as FinanceTx).campaigns" :key="line.campaign_id" class="block font-mono text-xs">
            {{ line.campaign_id }} · {{ money(Number(line.amount)) }}
          </span>
        </template>
      </template>
    </DataTable>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { demand } from '@/api/demand'
import type { FinanceBalance, FinanceTx } from '@/api/types'
import { money } from '@/catalog'
import BalanceFigures from '@/components/BalanceFigures.vue'
import DataTable, { type Column } from '@/components/DataTable.vue'
import PageHeader from '@/components/PageHeader.vue'
import { refreshOwnBalance } from '@/ownBalance'

const balance = ref<FinanceBalance | null>(null)

const columns: Column[] = [
  { key: 'created_at', header: 'Дата' },
  { key: 'kind', header: 'Проводка' },
  { key: 'amount', header: 'Сумма' },
  { key: 'comment', header: 'Комментарий' },
  { key: 'campaigns', header: 'Кампании' },
]

onMounted(async () => {
  balance.value = await demand.finance.balance()
  await refreshOwnBalance()
})

function kindLabel(kind: string) {
  if (kind === 'credit') return 'Пополнение'
  if (kind === 'debit') return 'Списание'
  if (kind === 'spend') return 'Расход'
  return kind
}

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getDate())}.${pad(date.getMonth() + 1)}.${date.getFullYear()} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}
</script>
