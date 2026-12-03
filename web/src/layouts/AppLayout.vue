<template>
  <div class="flex min-h-dvh bg-page">
    <div v-if="menuOpen" class="fixed inset-0 z-40 bg-black/60 lg:hidden" @click="menuOpen = false"></div>
    <aside
      class="shell-side fixed inset-y-0 left-0 z-50 flex w-60 flex-col px-3 py-5 transition-[transform,width] duration-200 lg:sticky lg:top-0 lg:h-dvh lg:translate-x-0"
      :class="[menuOpen ? 'translate-x-0' : '-translate-x-full', compact ? 'nav-compact' : '']"
      :style="{ paddingTop: 'calc(1.25rem + env(safe-area-inset-top, 0px))', paddingBottom: 'calc(1.25rem + env(safe-area-inset-bottom, 0px))' }"
    >
      <div class="nav-head mb-8 flex items-center justify-between gap-2 px-2">
        <BrandLockup to="/" :title="compact ? 'Развернуть меню' : 'Свернуть меню'" @click="onBrand" />
        <button type="button" class="btn btn-ghost btn-icon nav-close" aria-label="Закрыть меню" @click="menuOpen = false">
          <XMarkIcon class="h-5 w-5" />
        </button>
      </div>
      <nav class="flex flex-1 flex-col gap-1">
        <router-link
          v-for="item in items"
          :key="item.to"
          :to="item.to"
          class="nav-item flex items-center gap-3 rounded-2xl px-3 py-2.5 text-sm"
          :class="isActive(item.to) ? 'nav-item-active' : 'text-white/55 hover:bg-white/5 hover:text-white'"
          :title="item.label"
          @click="menuOpen = false"
        >
          <component :is="item.icon" class="nav-icon h-5 w-5 shrink-0" />
          <span class="nav-label">{{ item.label }}</span>
        </router-link>
      </nav>
      <div class="border-t border-white/8 px-2 pt-4">
        <a
          v-if="managerLink"
          class="nav-item mb-3 flex items-center gap-3 rounded-2xl px-3 py-2.5 text-sm text-white/70 hover:bg-white/5 hover:text-white"
          :href="managerLink"
          target="_blank"
          rel="noreferrer"
          title="Ваш персональный менеджер"
        >
          <ChatBubbleLeftEllipsisIcon class="nav-icon h-5 w-5 shrink-0" />
          <span class="nav-label min-w-0">
            <span class="block text-[11px] uppercase tracking-wide text-white/40">Ваш персональный менеджер</span>
            <span class="block truncate text-white/85">{{ managerName }}</span>
            <span class="block truncate text-pink-200">@{{ managerTelegram }}</span>
          </span>
        </a>
        <button type="button" class="btn btn-ghost w-full" title="Выйти" @click="logout">
          <ArrowRightOnRectangleIcon class="nav-icon h-5 w-5 shrink-0" />
          <span class="nav-label">Выйти</span>
        </button>
      </div>
    </aside>
    <div class="app-shell flex min-h-dvh min-w-0 flex-1 flex-col">
      <header
        class="shell-bar sticky top-0 z-30 flex flex-wrap items-center gap-3 px-4 py-3"
        :style="{ paddingTop: 'calc(0.75rem + env(safe-area-inset-top, 0px))' }"
      >
        <button type="button" class="btn btn-ghost btn-icon nav-open" aria-label="Меню" @click="menuOpen = true">
          <Bars3Icon class="h-5 w-5" />
        </button>
        <p class="font-mono text-sm text-white/80">{{ clock }}</p>
        <ThemeToggle />
        <BrandLockup class="lg:hidden" to="/" />
        <div class="ml-auto flex min-w-0 items-center justify-end">
          <router-link v-if="me" to="/profile" class="flex min-w-0 items-center gap-2">
            <span class="min-w-0 text-right">
              <p v-if="me.username" class="truncate text-sm text-white/80">{{ me.username }}</p>
              <p class="truncate text-xs text-white/55">{{ me.email }}</p>
            </span>
            <Avatar :name="me.username || me.email" />
          </router-link>
        </div>
      </header>
      <main class="flex-1 px-4 py-4 sm:px-8 sm:py-6" :style="{ paddingBottom: 'calc(1.5rem + env(safe-area-inset-bottom, 0px))' }">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowRightOnRectangleIcon, Bars3Icon, BeakerIcon, ChartBarIcon, ChatBubbleLeftEllipsisIcon, GlobeAltIcon, MegaphoneIcon, RectangleStackIcon, TagIcon, XMarkIcon } from '@heroicons/vue/24/solid'
import Avatar from '@/components/Avatar.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import BrandLockup from '@/components/BrandLockup.vue'
import { allowed, allowedAny, currentMe, forgetMe } from '@/api/access'
import { api } from '@/api/client'
import { demand } from '@/api/demand'
import { clearSession, session } from '@/api/session'
import { managerLink, managerName, managerTelegram } from '@/brand'
import { clockLabel, profileZone, setProfileZone } from '@/profile'

const route = useRoute()
const router = useRouter()
const menuOpen = ref(false)
const compact = ref(localStorage.getItem('dsp-nav-compact') === '1')

function toggleCompact() {
  compact.value = !compact.value
  localStorage.setItem('dsp-nav-compact', compact.value ? '1' : '0')
}

function onBrand(event: MouseEvent) {
  if (window.matchMedia('(min-width: 1024px)').matches) {
    event.preventDefault()
    toggleCompact()
    return
  }
  menuOpen.value = false
}
const me = currentMe()
const now = ref(new Date())
const clock = computed(() => clockLabel(profileZone.value, now.value))
let timer = 0

onMounted(async () => {
  timer = window.setInterval(() => {
    now.value = new Date()
  }, 1000)
  try {
    const profile = await demand.profile.get()
    setProfileZone(profile.timezone)
  } catch {
    setProfileZone('Europe/Moscow')
  }
})

onUnmounted(() => {
  window.clearInterval(timer)
})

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
  if (allowed('target_dictionary.access')) {
    list.push({ to: '/targets', label: 'Таргеты', icon: TagIcon })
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
.shell-side .nav-icon {
  transform: scale(1.08);
}
@media (min-width: 1024px) {
  .nav-open,
  .nav-close {
    display: none !important;
  }
  .shell-side.nav-compact {
    width: 4.5rem;
    padding-left: 0.5rem;
    padding-right: 0.5rem;
  }
  .nav-compact .nav-label,
  .nav-compact .brand-name {
    display: none;
  }
  .nav-compact .nav-item {
    justify-content: center;
    padding-left: 0.5rem;
    padding-right: 0.5rem;
  }
  .nav-compact .nav-head {
    flex-direction: column;
    align-items: center;
    padding-left: 0;
    padding-right: 0;
  }
}
</style>
