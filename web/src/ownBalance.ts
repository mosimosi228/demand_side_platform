import { ref } from 'vue'
import { demand } from '@/api/demand'
import type { FinanceBalance } from '@/api/types'

export const ownTotal = ref<number | null>(null)

export function partsOf(row: FinanceBalance | null | undefined) {
  const free = Number(row?.free ?? 0)
  const leased = Number(row?.leased ?? 0)
  return {
    free: Number.isFinite(free) ? free : 0,
    leased: Number.isFinite(leased) ? leased : 0,
    total: (Number.isFinite(free) ? free : 0) + (Number.isFinite(leased) ? leased : 0),
  }
}

export async function refreshOwnBalance() {
  try {
    const row = await demand.finance.balance()
    ownTotal.value = partsOf(row).total
  } catch {
    ownTotal.value = null
  }
}

export function clearOwnBalance() {
  ownTotal.value = null
}
