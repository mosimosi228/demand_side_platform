<template>
  <div>
    <PageHeader title="Финансы" subtitle="Пополнение и списание со счёта." />

    <div class="flex flex-col gap-4 lg:flex-row lg:items-start">
      <div class="order-2 min-w-0 flex-1 lg:order-1">
        <DataTable
          v-if="userId"
          :key="`${userId}-${tableKey}`"
          :client="api"
          :data-url="`/finance/users/${userId}/transactions`"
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

      <form class="order-1 w-full lg:order-2 lg:w-96 lg:shrink-0" @submit.prevent="submit">
        <div class="mb-3 flex justify-end gap-2">
          <button type="submit" class="btn btn-primary" :disabled="saving || !canSubmit">
            Пополнить
          </button>
          <button type="button" class="btn btn-primary" :disabled="saving || !canDebit" @click="run('debit')">
            Списать
          </button>
        </div>
        <div class="card space-y-4">
          <BalanceFigures v-if="balance" compact :row="balance" />
          <Field label="Пользователь">
            <SelectField v-model="userId" :options="peopleOptions" :allow-empty="false" placeholder="Найдите человека" />
          </Field>
          <Field label="Сумма" :hint="freeHint">
            <input v-model="amount" class="input font-mono" type="text" inputmode="decimal" required placeholder="0.000" />
          </Field>
          <Field label="Комментарий">
            <input v-model="comment" class="input" type="text" maxlength="500" />
          </Field>
          <p v-if="error" class="text-sm text-pink-300">{{ error }}</p>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { currentMe } from '@/api/access'
import { demand } from '@/api/demand'
import type { FinanceBalance, FinanceTx, Person } from '@/api/types'
import { money } from '@/catalog'
import BalanceFigures from '@/components/BalanceFigures.vue'
import DataTable, { type Column } from '@/components/DataTable.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import SelectField, { type SelectOption } from '@/components/SelectField.vue'
import { partsOf, refreshOwnBalance } from '@/ownBalance'

const people = ref<Person[]>([])
const peopleOptions = computed<SelectOption<string>[]>(() =>
  people.value.map((person) => ({
    value: person.id,
    title: person.username && person.email ? `${person.username} · ${person.email}` : person.username || person.email,
  })),
)
const userId = ref('')
const amount = ref('')
const comment = ref('')
const balance = ref<FinanceBalance | null>(null)
const saving = ref(false)
const error = ref('')
const key = ref('')
const tableKey = ref(0)
const me = currentMe()

const columns: Column[] = [
  { key: 'created_at', header: 'Дата' },
  { key: 'kind', header: 'Проводка' },
  { key: 'amount', header: 'Сумма' },
  { key: 'comment', header: 'Комментарий' },
  { key: 'campaigns', header: 'Кампании' },
]

const freeAmount = computed(() => partsOf(balance.value).free)
const amountNumber = computed(() => Number(String(amount.value).replace(',', '.')))
const canSubmit = computed(() => userId.value !== '' && amountNumber.value > 0)
const canDebit = computed(() => canSubmit.value && amountNumber.value <= freeAmount.value)
const freeHint = computed(() => (balance.value ? `Списать можно не больше ${money(freeAmount.value)}` : ''))

onMounted(async () => {
  people.value = await demand.users.list()
  const self = me.value?.id
  if (self && people.value.some((person) => person.id === self)) userId.value = self
})

watch(userId, async (id) => {
  error.value = ''
  key.value = ''
  if (!id) {
    balance.value = null
    return
  }
  balance.value = await demand.finance.userBalance(id)
})

function kindLabel(kindName: string) {
  if (kindName === 'credit') return 'Пополнение'
  if (kindName === 'debit') return 'Списание'
  if (kindName === 'spend') return 'Расход'
  return kindName
}

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getDate())}.${pad(date.getMonth() + 1)}.${date.getFullYear()} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function submit() {
  void run('credit')
}

async function run(next: 'credit' | 'debit') {
  error.value = ''
  if (!userId.value || !(amountNumber.value > 0)) return
  if (next === 'debit' && amountNumber.value > freeAmount.value) {
    error.value = `Списать можно не больше ${money(freeAmount.value)}`
    return
  }
  if (!key.value) key.value = crypto.randomUUID()
  saving.value = true
  const body = {
    amount: amount.value.replace(',', '.'),
    idempotency_key: key.value,
    comment: comment.value,
  }
  try {
    balance.value = next === 'credit'
      ? await demand.finance.credit(userId.value, body)
      : await demand.finance.debit(userId.value, body)
    key.value = ''
    amount.value = ''
    comment.value = ''
    tableKey.value += 1
    if (me.value?.id === userId.value) await refreshOwnBalance()
  } catch (err) {
    const text = (err as { response?: { data?: { error?: string } } }).response?.data?.error
    error.value = text || 'Не получилось записать проводку'
  } finally {
    saving.value = false
  }
}
</script>
