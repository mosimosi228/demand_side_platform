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
        <button class="btn btn-primary mt-2" type="submit" :disabled="pending">
          {{ register ? 'Создать' : 'Войти' }}
        </button>
      </form>
      <router-link class="mt-4 inline-block text-sm text-pink-200" :to="register ? '/login' : '/register'">
        {{ register ? 'Уже есть вход' : 'Нет входа, зарегистрироваться' }}
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BrandLockup from '@/components/BrandLockup.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import Field from '@/components/Field.vue'
import { api } from '@/api/client'
import { saveSession, type Session } from '@/api/session'

const props = defineProps<{ register?: boolean }>()
const route = useRoute()
const router = useRouter()
const email = ref('')
const password = ref('')
const pending = ref(false)

async function submit() {
  pending.value = true
  try {
    const path = props.register ? '/auth/register' : '/auth/login'
    const { data } = await api.post<Session>(path, { email: email.value.trim(), password: password.value })
    saveSession(data)
    const next = typeof route.query.next === 'string' ? route.query.next : '/'
    await router.replace(next.startsWith('/') ? next : '/')
  } finally {
    pending.value = false
  }
}
</script>
