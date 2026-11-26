<template>
  <div class="flex min-h-dvh bg-[#07061a]">
    <div v-if="menuOpen" class="fixed inset-0 z-40 bg-black/60 lg:hidden" @click="menuOpen = false"></div>
    <aside
      class="fixed inset-y-0 left-0 z-50 flex w-60 flex-col border-r border-white/8 bg-[#0b0918] px-3 py-5 transition-transform duration-200 lg:sticky lg:top-0 lg:h-dvh lg:translate-x-0"
      :class="menuOpen ? 'translate-x-0' : '-translate-x-full'"
      :style="{ paddingTop: 'calc(1.25rem + env(safe-area-inset-top, 0px))', paddingBottom: 'calc(1.25rem + env(safe-area-inset-bottom, 0px))' }"
    >
      <div class="mb-8 flex items-center justify-between gap-2 px-2">
        <BrandLockup to="/" @click="menuOpen = false" />
        <button type="button" class="btn btn-ghost btn-icon nav-close" aria-label="Закрыть меню" @click="menuOpen = false">
          <XMarkIcon class="h-5 w-5" />
        </button>
      </div>
      <nav class="flex flex-1 flex-col gap-1">
        <router-link
          v-for="item in items"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 rounded-2xl px-3 py-2.5 text-sm text-white/55 transition hover:bg-white/5 hover:text-white"
          :class="isActive(item.to) ? '!bg-pink-500/15 !text-pink-200 shadow-[inset_3px_0_0_#ff2d8a]' : ''"
          @click="menuOpen = false"
        >
          <component :is="item.icon" class="h-4 w-4" />
          {{ item.label }}
        </router-link>
      </nav>
      <div class="border-t border-white/8 px-2 pt-4">
        <p v-if="me" class="truncate text-xs text-white/55">{{ me.email }}</p>
        <p v-if="me" class="mb-3 text-xs text-white/35">{{ me.role }}</p>
        <button type="button" class="btn btn-ghost w-full" @click="logout">Выйти</button>
      </div>
    </aside>
    <div class="flex min-h-dvh min-w-0 flex-1 flex-col bg-[radial-gradient(900px_420px_at_90%_-10%,rgba(255,45,138,0.16),transparent),radial-gradient(700px_360px_at_10%_0%,rgba(94,231,255,0.08),transparent)]">
      <header
        class="sticky top-0 z-30 flex items-center gap-3 border-b border-white/8 bg-[#07061a]/90 px-4 py-3 backdrop-blur lg:hidden"
        :style="{ paddingTop: 'calc(0.75rem + env(safe-area-inset-top, 0px))' }"
      >
        <button type="button" class="btn btn-ghost btn-icon" aria-label="Меню" @click="menuOpen = true">
          <Bars3Icon class="h-5 w-5" />
        </button>
        <BrandLockup to="/" />
      </header>
      <main class="flex-1 px-4 py-4 sm:px-8 sm:py-6" :style="{ paddingBottom: 'calc(1.5rem + env(safe-area-inset-bottom, 0px))' }">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Bars3Icon, BeakerIcon, ChartBarIcon, GlobeAltIcon, MegaphoneIcon, RectangleStackIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import BrandLockup from '@/components/BrandLockup.vue'
import { allowed, allowedAny, currentMe, forgetMe } from '@/api/access'
import { api } from '@/api/client'
import { clearSession, session } from '@/api/session'

const route = useRoute()
const router = useRouter()
const menuOpen = ref(false)
const me = currentMe()

async function logout() {
  const current = session()
  if (current) {
    await api.post('/auth/logout', { refresh_token: current.refresh_token }).catch(() => undefined)
  }
  clearSession()
  forgetMe()
  await router.push('/login')
}

const items = computed(() => {
  const list = [
    { to: '/', label: 'Аукционы', icon: RectangleStackIcon },
    { to: '/campaigns', label: 'Кампании', icon: MegaphoneIcon },
    { to: '/stats', label: 'Статистика', icon: ChartBarIcon },
  ]
  if (allowedAny('source.create', 'source.update', 'source.delete')) {
    list.push({ to: '/sources', label: 'Источники', icon: GlobeAltIcon })
  }
  if (allowed('auction.test')) {
    list.push({ to: '/auction-test', label: 'Тест аукциона', icon: BeakerIcon })
  }
  return list
})

watch(
  () => route.path,
  () => {
    menuOpen.value = false
  },
)

function isActive(to: string) {
  if (to === '/') return route.path === '/' || route.path.startsWith('/auctions')
  return route.path === to || route.path.startsWith(`${to}/`)
}
</script>

<style>
@media (min-width: 1024px) {
  .nav-close {
    display: none !important;
  }
}
</style>
