<template>
  <div class="relative flex min-h-dvh items-center justify-center bg-page px-4 py-8">
    <ThemeToggle class="absolute right-4 top-4" />
    <div class="sheet sheet-glass w-full max-w-md rounded-3xl p-6 sm:p-8">
      <BrandLockup class="mb-6" />
      <h1 class="font-display text-3xl text-white">Подтверждение почты</h1>
      <p class="mt-2 text-sm text-white/50">{{ lead }}</p>
      <button v-if="token && !done" class="btn btn-primary mt-6" type="button" :disabled="pending" @click="confirm">
        Подтвердить почту
      </button>
      <router-link class="btn btn-ghost mt-4" to="/login">К входу</router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import BrandLockup from '@/components/BrandLockup.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import { account } from '@/api/account'
import { ensureMe, forgetMe } from '@/api/access'
import { session } from '@/api/session'

const token = ref('')
const pending = ref(false)
const done = ref(false)
const failed = ref(false)
const lead = computed(() => {
  if (!token.value) return 'В ссылке нет кода. Откройте письмо ещё раз.'
  if (done.value) return 'Почта подтверждена.'
  if (failed.value) return 'Ссылка недействительна или устарела.'
  return 'Нажмите кнопку, чтобы подтвердить адрес.'
})

function tokenFromHash() {
  const raw = window.location.hash.replace(/^#/, '')
  if (!raw) return ''
  try {
    return decodeURIComponent(raw).trim()
  } catch {
    return raw.trim()
  }
}

onMounted(() => {
  token.value = tokenFromHash()
  window.addEventListener('hashchange', readToken)
})

onUnmounted(() => {
  window.removeEventListener('hashchange', readToken)
})

function readToken() {
  token.value = tokenFromHash()
}

async function confirm() {
  pending.value = true
  failed.value = false
  try {
    await account.confirmEmail(token.value)
    done.value = true
    if (session()) {
      forgetMe()
      await ensureMe()
    }
  } catch {
    if (!done.value) failed.value = true
  } finally {
    pending.value = false
  }
}
</script>
