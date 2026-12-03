<template>
  <div class="mx-auto w-full max-w-3xl">
    <PageHeader title="Профиль" subtitle="Человек, который входит в консоль." />
    <div class="grid gap-10">
      <form class="grid gap-5" @submit.prevent="saveIdentity">
        <div class="flex items-center gap-4">
          <Avatar :name="username || email" size="lg" />
          <div class="min-w-0">
            <h2 class="font-display text-xl text-white">Данные</h2>
            <p class="mt-1 truncate text-sm text-white/50">{{ email }}</p>
          </div>
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <Field label="Имя">
            <input
              :value="username"
              class="input"
              autocomplete="username"
              minlength="2"
              maxlength="64"
              pattern="[a-z0-9][a-z0-9_.-]{1,63}"
              required
              @input="onUsername"
            />
          </Field>
          <Field label="Пояс">
            <select v-model="zone" class="input">
              <option v-for="item in zones" :key="item" :value="item">{{ item }}</option>
            </select>
          </Field>
        </div>
        <Field label="Почта">
          <input class="input" :value="email" type="email" readonly />
        </Field>
        <div class="grid gap-4 sm:grid-cols-2">
          <Field label="Telegram">
            <input v-model="telegram" class="input" autocomplete="off" maxlength="128" placeholder="Необязательно" />
          </Field>
          <Field label="WhatsApp">
            <input v-model="whatsapp" class="input" autocomplete="off" maxlength="128" placeholder="Необязательно" />
          </Field>
        </div>
        <p class="text-sm text-white/50">
          {{ emailVerified ? 'Почта подтверждена.' : 'Почта не подтверждена, кампанию создать нельзя.' }}
          <button
            v-if="!emailVerified"
            class="ml-2 font-semibold text-pink-200 hover:text-white"
            type="button"
            :disabled="mailBusy"
            @click="sendMail"
          >
            Отправить ещё раз
          </button>
        </p>
        <p class="text-xs text-white/40">{{ zone }} {{ offset }}. Имя: латиница, цифры и символы _ . -</p>
        <div class="flex items-center justify-between gap-3 rounded-2xl border border-[var(--hairline)] bg-[var(--fill-faint)] px-4 py-3">
          <button class="btn btn-ghost" type="button" :disabled="!identityDirty || identityBusy" @click="resetIdentity">Отмена</button>
          <p class="min-w-0 flex-1 text-center text-sm text-white/55">{{ identityDirty ? 'Есть несохранённые изменения' : 'Изменений нет' }}</p>
          <button class="btn btn-primary" :disabled="!identityDirty || identityBusy">Сохранить</button>
        </div>
      </form>

      <section v-if="credsOk && !hasPassword" class="grid gap-5">
        <div>
          <h2 class="font-display text-xl text-white">Пароль</h2>
          <p class="mt-1 text-sm text-white/50">После пароля можно подключить приложение.</p>
        </div>
        <form class="grid gap-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end" @submit.prevent="saveFirstPassword">
          <Field label="Новый пароль">
            <input v-model="firstPassword" class="input" type="password" autocomplete="new-password" minlength="8" maxlength="72" required />
          </Field>
          <button class="btn btn-primary" :disabled="passwordBusy">Задать пароль</button>
        </form>
      </section>

      <section v-if="credsOk && hasPassword" class="grid gap-5">
        <div>
          <h2 class="font-display text-xl text-white">Пароль</h2>
          <p class="mt-1 text-sm text-white/50">Смена пароля входа.</p>
        </div>
        <form class="grid gap-4" @submit.prevent="savePassword">
          <div class="grid gap-4 sm:grid-cols-2">
            <Field label="Текущий пароль">
              <input v-model="currentPassword" class="input" type="password" autocomplete="current-password" maxlength="72" required />
            </Field>
            <Field label="Новый пароль">
              <input v-model="nextPassword" class="input" type="password" autocomplete="new-password" minlength="8" maxlength="72" required />
            </Field>
          </div>
          <div class="flex justify-end">
            <button class="btn btn-primary" :disabled="passwordBusy">Сменить пароль</button>
          </div>
        </form>
      </section>

      <section v-if="credsOk && hasPassword" class="grid gap-5">
        <div>
          <h2 class="font-display text-xl text-white">Приложение</h2>
          <p class="mt-1 text-sm text-white/50">
            {{ totp === 'active' ? 'Подключено. Выключение просит код.' : totp === 'pending' ? 'Код ещё не подтверждён.' : 'Не подключено.' }}
          </p>
        </div>
        <form v-if="totp === 'active'" class="flex flex-wrap items-end justify-between gap-4" @submit.prevent="disableTotp">
          <Field label="Код из приложения">
            <TotpDigits v-model="disableCode" />
          </Field>
          <button class="btn btn-ghost" :disabled="totpBusy || disableCode.length < 6">Выключить</button>
        </form>
        <div v-else class="flex justify-end">
          <button class="btn btn-primary" type="button" :disabled="totpBusy" @click="openTotp">
            {{ totp === 'pending' ? 'Показать QR' : 'Подключить' }}
          </button>
        </div>
      </section>
    </div>

    <Teleport to="body">
      <div
        v-if="totpOpen"
        class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/70 p-4 sm:items-center"
        @click.self="closeTotp"
      >
        <div class="my-auto w-full max-w-md">
          <div class="mb-3 flex justify-end">
            <button type="button" class="btn btn-ghost btn-icon" aria-label="Закрыть" @click="closeTotp">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>
          <form v-if="!setup" class="card sheet-glass grid gap-5 p-6 text-center sm:p-8" @submit.prevent="startTotp">
            <div class="mx-auto grid h-11 w-11 place-items-center rounded-full border border-[var(--hairline)] text-pink-200">
              <QrCodeIcon class="h-5 w-5" />
            </div>
            <div>
              <h2 class="font-display text-2xl text-white">Подключить приложение</h2>
              <p class="mt-2 text-sm text-white/50">Введите пароль, затем отсканируйте код.</p>
            </div>
            <Field class="w-full text-left" label="Текущий пароль">
              <input v-model="totpPassword" class="input" type="password" autocomplete="current-password" maxlength="72" required />
            </Field>
            <button class="btn btn-primary h-11 w-full" :disabled="totpBusy">Показать QR</button>
          </form>
          <section v-else-if="!codeStep" class="card sheet-glass grid justify-items-center gap-4 p-6 text-center sm:p-8">
            <div class="grid h-11 w-11 place-items-center rounded-full border border-[var(--hairline)] text-pink-200">
              <QrCodeIcon class="h-5 w-5" />
            </div>
            <div>
              <h2 class="font-display text-2xl text-white">Подключить приложение</h2>
              <p class="mt-2 text-sm text-white/50">Откройте приложение и отсканируйте код.</p>
            </div>
            <TotpQr :value="setup.otpauth" />
            <div class="flex w-full items-center gap-2 rounded-xl border border-[var(--hairline)] bg-[var(--fill-faint)] px-3 py-2">
              <p class="min-w-0 flex-1 break-all text-left font-mono text-xs text-white/70">{{ setup.secret }}</p>
              <button class="btn btn-ghost btn-icon shrink-0" type="button" aria-label="Скопировать код" @click="copySecret">
                <ClipboardIcon class="h-4 w-4" />
              </button>
            </div>
            <button class="btn btn-primary h-11 w-full" type="button" @click="codeStep = true">Дальше</button>
            <button class="text-sm text-white/45 hover:text-white" type="button" :disabled="totpBusy" @click="setup = null">Новый QR</button>
          </section>
          <form v-else class="card sheet-glass grid justify-items-center gap-4 p-6 text-center sm:p-8" @submit.prevent="confirmTotp">
            <div class="grid h-11 w-11 place-items-center rounded-full border border-[var(--hairline)] text-pink-200">
              <QrCodeIcon class="h-5 w-5" />
            </div>
            <div>
              <h2 class="font-display text-2xl text-white">Код из приложения</h2>
              <p class="mt-2 text-sm text-white/50">Введите шесть цифр.</p>
            </div>
            <TotpDigits ref="codeBoxes" v-model="totpCode" split />
            <button class="btn btn-primary h-11 w-full" :disabled="totpBusy || totpCode.length < 6">Подтвердить</button>
            <button class="text-sm text-white/45 hover:text-white" type="button" @click="codeStep = false">К коду</button>
          </form>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ClipboardIcon, QrCodeIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { useToast } from 'vue-toast-notification'
import { account, type TotpSetup } from '@/api/account'
import { currentMe, patchMe } from '@/api/access'
import { demand } from '@/api/demand'
import Avatar from '@/components/Avatar.vue'
import Field from '@/components/Field.vue'
import PageHeader from '@/components/PageHeader.vue'
import TotpDigits from '@/components/TotpDigits.vue'
import TotpQr from '@/components/TotpQr.vue'
import { setProfileZone, zoneOffset } from '@/profile'

const toast = useToast()
const me = currentMe()
const zone = ref('Europe/Moscow')
const zones = ref<string[]>([])
const zoneBusy = ref(false)
const identityBusy = computed(() => nameBusy.value || zoneBusy.value)
const offset = computed(() => zoneOffset(zone.value))

const username = ref('')
const savedUsername = ref('')
const savedZone = ref('Europe/Moscow')
const telegram = ref('')
const whatsapp = ref('')
const savedTelegram = ref('')
const savedWhatsapp = ref('')
const nameBusy = ref(false)
const identityDirty = computed(
  () =>
    username.value !== savedUsername.value ||
    zone.value !== savedZone.value ||
    telegram.value !== savedTelegram.value ||
    whatsapp.value !== savedWhatsapp.value,
)
const email = computed(() => me.value?.email || '')
const emailVerified = computed(() => me.value?.email_verified === true)
const mailBusy = ref(false)

const credsOk = ref(false)
const hasPassword = ref(false)
const totp = ref('off')
const passwordBusy = ref(false)
const firstPassword = ref('')
const currentPassword = ref('')
const nextPassword = ref('')
const totpPassword = ref('')
const totpCode = ref('')
const disableCode = ref('')
const totpBusy = ref(false)
const totpOpen = ref(false)
const codeStep = ref(false)
const setup = ref<TotpSetup | null>(null)
const codeBoxes = ref<{ focus: () => void } | null>(null)

onMounted(async () => {
  window.addEventListener('keydown', onKey)
  const profile = await demand.profile.get()
  zone.value = profile.timezone
  zones.value = profile.zones
  setProfileZone(profile.timezone)
  username.value = me.value?.username || ''
  savedUsername.value = username.value
  savedZone.value = zone.value
  try {
    const row = await account.get()
    if (username.value === savedUsername.value && zone.value === savedZone.value) applyAccount(row)
  } catch {
    savedTelegram.value = telegram.value
    savedWhatsapp.value = whatsapp.value
  }
  try {
    const state = await account.credentials()
    hasPassword.value = state.password
    totp.value = state.totp || 'off'
    credsOk.value = true
  } catch {
    credsOk.value = false
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
})

watch(codeStep, (value) => {
  if (!value) return
  void nextTick(() => codeBoxes.value?.focus())
})

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape' && totpOpen.value) closeTotp()
}

function onUsername(event: Event) {
  const target = event.target
  if (!(target instanceof HTMLInputElement)) return
  username.value = target.value.toLowerCase()
}

function applyAccount(row: { username: string; telegram: string; whatsapp: string }) {
  if (row.username) {
    username.value = row.username
    savedUsername.value = row.username
    patchMe({ username: row.username })
  }
  telegram.value = row.telegram || ''
  whatsapp.value = row.whatsapp || ''
  savedTelegram.value = telegram.value
  savedWhatsapp.value = whatsapp.value
}

function contactOrNull(value: string) {
  const trimmed = value.trim()
  return trimmed ? trimmed : null
}

function resetIdentity() {
  username.value = savedUsername.value
  zone.value = savedZone.value
  telegram.value = savedTelegram.value
  whatsapp.value = savedWhatsapp.value
}

async function copySecret() {
  if (!setup.value?.secret) return
  try {
    await navigator.clipboard.writeText(setup.value.secret)
    toast.success('Код скопирован', { position: 'top-right' })
  } catch {
    toast.error('Не удалось скопировать код', { position: 'top-right' })
  }
}

function openTotp() {
  totpCode.value = ''
  codeStep.value = false
  totpOpen.value = true
}

function closeTotp() {
  totpOpen.value = false
  codeStep.value = false
  totpPassword.value = ''
}

async function saveIdentity() {
  nameBusy.value = true
  zoneBusy.value = true
  try {
    const [savedName, savedProfile] = await Promise.all([
      account.save({
        username: username.value.trim().toLowerCase(),
        telegram: contactOrNull(telegram.value),
        whatsapp: contactOrNull(whatsapp.value),
      }),
      demand.profile.save(zone.value),
    ])
    applyAccount(savedName)
    username.value = savedName.username
    patchMe({ username: savedName.username })
    zone.value = savedProfile.timezone
    zones.value = savedProfile.zones
    setProfileZone(savedProfile.timezone)
    savedUsername.value = username.value
    savedZone.value = zone.value
    toast.success('Сохранено', { position: 'top-right' })
  } finally {
    nameBusy.value = false
    zoneBusy.value = false
  }
}

async function sendMail() {
  mailBusy.value = true
  try {
    await account.sendEmail()
    toast.success('Письмо отправлено. После перехода по ссылке обновите страницу.', { position: 'top-right' })
  } finally {
    mailBusy.value = false
  }
}

async function saveFirstPassword() {
  passwordBusy.value = true
  try {
    await account.firstPassword(firstPassword.value)
    firstPassword.value = ''
    hasPassword.value = true
    toast.success('Пароль задан', { position: 'top-right' })
  } finally {
    passwordBusy.value = false
  }
}

async function savePassword() {
  passwordBusy.value = true
  try {
    await account.changePassword(currentPassword.value, nextPassword.value)
    currentPassword.value = ''
    nextPassword.value = ''
    toast.success('Пароль изменён', { position: 'top-right' })
  } finally {
    passwordBusy.value = false
  }
}

async function startTotp() {
  totpBusy.value = true
  try {
    setup.value = await account.startTotp(totpPassword.value)
    totpPassword.value = ''
    totpCode.value = ''
    totp.value = 'pending'
  } finally {
    totpBusy.value = false
  }
}

async function confirmTotp() {
  totpBusy.value = true
  try {
    const state = await account.confirmTotp(totpCode.value.trim())
    totp.value = state.totp || 'active'
    setup.value = null
    totpCode.value = ''
    closeTotp()
    toast.success('Приложение подключено', { position: 'top-right' })
  } finally {
    totpBusy.value = false
  }
}

async function disableTotp() {
  totpBusy.value = true
  try {
    const state = await account.disableTotp(disableCode.value.trim())
    totp.value = state.totp || 'off'
    disableCode.value = ''
    setup.value = null
    toast.success('Приложение выключено', { position: 'top-right' })
  } finally {
    totpBusy.value = false
  }
}
</script>
