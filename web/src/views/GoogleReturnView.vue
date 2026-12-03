<template>
  <div class="relative flex min-h-dvh items-center justify-center bg-page px-4 py-8">
    <ThemeToggle class="absolute right-4 top-4" />
    <div class="sheet sheet-glass w-full max-w-md rounded-3xl p-6 sm:p-8">
      <BrandLockup class="mb-6" />
      <h1 class="font-display text-3xl text-white">Вход через Google</h1>
      <p class="mt-2 text-sm text-white/50">{{ message }}</p>
      <router-link class="btn btn-ghost mt-6" to="/login">К входу</router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BrandLockup from '@/components/BrandLockup.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { account } from '@/api/account'
import { saveSession, type Session } from '@/api/session'

const route = useRoute()
const router = useRouter()
const message = ref('Завершаем вход.')

onMounted(async () => {
  const error = typeof route.query.error === 'string' ? route.query.error : ''
  const code = typeof route.query.code === 'string' ? route.query.code : ''
  const state = typeof route.query.state === 'string' ? route.query.state : ''
  if (error || !code || !state) {
    message.value = 'Google не пустил. Войдите почтой или попробуйте ещё раз.'
    return
  }
  try {
    const { data } = await account.google(code, state)
    saveSession(data as Session)
    await router.replace('/')
  } catch {
    message.value = 'Вход через Google не удался.'
  }
})
</script>
