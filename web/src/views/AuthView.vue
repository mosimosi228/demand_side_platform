<template>
  <div class="relative flex min-h-dvh items-center justify-center bg-page px-4 py-8">
    <ThemeToggle class="absolute right-4 top-4" />
    <div class="sheet sheet-glass w-full max-w-md rounded-3xl p-6 sm:p-8">
      <BrandLockup class="mb-6" />
      <h1 class="font-display text-3xl text-white">{{ register ? 'Регистрация' : 'Вход' }}</h1>
      <p class="mt-2 text-sm text-white/50">
        {{ register ? 'Новый человек получает роль user.' : 'Почта и пароль от консоли.' }}
      </p>
      <form class="mt-6 flex flex-col gap-4" @submit.prevent="submit">
        <Field label="Почта">
          <input v-model="email" class="input" type="email" autocomplete="email" required />
        </Field>
        <Field label="Пароль">
          <input
            v-model="password"
            class="input"
            type="password"
            :autocomplete="register ? 'new-password' : 'current-password'"
            minlength="8"
            required
          />
        </Field>
        <Field v-if="!register && showCode" label="Код приложения">
          <TotpDigits ref="codeBoxes" v-model="code" split />
        </Field>
        <button v-if="!register && !showCode" class="btn btn-ghost" type="button" :disabled="pending" @click="showCode = true">
          Есть код приложения
        </button>
        <button v-else-if="!register" class="btn btn-ghost" type="button" :disabled="pending" @click="hideCode">
          Код не нужен
        </button>
        <button class="btn btn-primary mt-2" type="submit" :disabled="pending || codeBlocked">
          {{ register ? '+ Создать' : 'Войти' }}
        </button>
      </form>
      <a v-if="google" class="btn btn-ghost mt-4 w-full" :href="googleStartURL()">Войти через Google</a>
      <router-link class="mt-4 inline-block text-sm text-pink-200" :to="register ? '/login' : '/register'">
        {{ register ? 'Уже есть вход' : 'Нет входа, зарегистрироваться' }}
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BrandLockup from '@/components/BrandLockup.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import Field from '@/components/Field.vue'
import TotpDigits from '@/components/TotpDigits.vue'
import { account, googleStartURL } from '@/api/account'
import { api } from '@/api/client'
import { saveSession, type Session } from '@/api/session'

const props = defineProps<{ register?: boolean }>()
const route = useRoute()
const router = useRouter()
const email = ref('')
const password = ref('')
const code = ref('')
const showCode = ref(false)
const codeBoxes = ref<{ focus: () => void } | null>(null)
const google = ref(false)
const pending = ref(false)
const codeBlocked = computed(() => !props.register && showCode.value && code.value.length < 6)

onMounted(async () => {
  try {
    google.value = (await account.providers()).google
  } catch {
    google.value = false
  }
})

watch(showCode, (value) => {
  if (!value) return
  void nextTick(() => codeBoxes.value?.focus())
})

function hideCode() {
  showCode.value = false
  code.value = ''
}

async function submit() {
  pending.value = true
  try {
    const path = props.register ? '/auth/register' : '/auth/login'
    const body: { email: string; password: string; code?: string } = {
      email: email.value.trim(),
      password: password.value,
    }
    const totp = code.value.replace(/\D/g, '')
    if (!props.register && showCode.value && totp.length === 6) body.code = totp
    const { data } = await api.post<Session>(path, body)
    saveSession(data)
    const nextPath = typeof route.query.next === 'string' ? route.query.next : '/'
    await router.replace(nextPath.startsWith('/') ? nextPath : '/')
  } finally {
    pending.value = false
  }
}
</script>
