<template>
  <div class="flex min-h-dvh">
    <div v-if="menuOpen" class="nav-scrim fixed inset-0 z-40 bg-black/60 lg:hidden" @click="menuOpen = false"></div>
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
        class="shell-bar app-header sticky top-0 z-30 px-4 py-3"
        :style="{ paddingTop: 'calc(0.75rem + env(safe-area-inset-top, 0px))' }"
      >
        <div class="app-header__mobile">
          <div class="app-header__top">
            <BrandLockup to="/" />
            <ThemeToggle />
          </div>
          <p class="app-header__clock">{{ clock }}</p>
        </div>
        <div class="app-header__desktop">
          <p class="font-mono text-sm text-white/80">{{ clock }}</p>
          <ThemeToggle />
          <div class="ml-auto flex min-w-0 items-center justify-end gap-4">
            <router-link
              v-if="ownTotal !== null"
              to="/balance"
              class="flex items-baseline gap-2"
              title="Свободно и зарезервировано под ставки"
            >
              <span class="text-[11px] font-semibold uppercase tracking-wider text-white/45">Баланс</span>
              <span class="font-mono text-sm text-white">{{ money(ownTotal) }}</span>
            </router-link>
            <router-link v-if="me" to="/profile" class="flex min-w-0 items-center gap-2">
              <span class="min-w-0 text-right">
                <p v-if="me.username" class="truncate text-sm text-white/80">{{ me.username }}</p>
                <p class="truncate text-xs text-white/55">{{ me.email }}</p>
              </span>
              <Avatar :name="me.username || me.email" />
            </router-link>
          </div>
        </div>
      </header>
      <main class="app-main flex-1 px-4 py-4 sm:px-8 sm:py-6">
        <router-view />
      </main>
      <nav class="app-dock lg:hidden" aria-label="Разделы">
        <div ref="dockEl" class="app-dock__scroll">
        <template v-for="item in dockItems" :key="item.key">
          <router-link
            v-if="item.to"
            :to="item.to"
            class="app-dock__item"
            :class="{ 'is-active': isActive(item.to) }"
            :title="item.title || item.label"
          >
            <Avatar v-if="item.avatar" size="sm" :name="me?.username || me?.email" />
            <component :is="item.icon" v-else class="h-5 w-5 shrink-0" />
            <span class="app-dock__label">{{ item.label }}</span>
          </router-link>
          <a
            v-else-if="item.href"
            class="app-dock__item"
            :href="item.href"
            target="_blank"
            rel="noreferrer"
            :title="item.title || item.label"
          >
            <component :is="item.icon" class="h-5 w-5 shrink-0" />
            <span class="app-dock__label">{{ item.label }}</span>
          </a>
          <button v-else type="button" class="app-dock__item" :title="item.title || item.label" @click="logout">
            <component :is="item.icon" class="h-5 w-5 shrink-0" />
            <span class="app-dock__label">{{ item.label }}</span>
          </button>
        </template>
        </div>
      </nav>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowRightOnRectangleIcon, BanknotesIcon, BeakerIcon, ChartBarIcon, ChatBubbleLeftEllipsisIcon, GlobeAltIcon, MegaphoneIcon, RectangleStackIcon, TagIcon, WalletIcon, XMarkIcon } from '@heroicons/vue/24/solid'
import type { Component } from 'vue'
import Avatar from '@/components/Avatar.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import BrandLockup from '@/components/BrandLockup.vue'
import { allowed, allowedAny, currentMe, forgetMe } from '@/api/access'
import { api } from '@/api/client'
import { demand } from '@/api/demand'
import { loadMediaConfig } from '@/api/preview'
import { clearSession, session } from '@/api/session'
import { managerLink, managerName, managerTelegram } from '@/brand'
import { money } from '@/catalog'
import { clearOwnBalance, ownTotal, refreshOwnBalance } from '@/ownBalance'
import { clockLabel, profileZone, setProfileZone } from '@/profile'

const route = useRoute()
const router = useRouter()
const menuOpen = ref(false)
const compact = ref(localStorage.getItem('dsp-nav-compact') === '1')
const dockEl = ref<HTMLElement | null>(null)

function showActiveDock() {
  dockEl.value?.querySelector('.is-active')?.scrollIntoView({ inline: 'start', block: 'nearest', behavior: 'smooth' })
}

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
let balanceTimer = 0

onMounted(async () => {
  timer = window.setInterval(() => {
    now.value = new Date()
  }, 1000)
  await nextTick()
  showActiveDock()
  try {
    await loadMediaConfig()
    const profile = await demand.profile.get()
    setProfileZone(profile.timezone)
  } catch {
    setProfileZone('Europe/Moscow')
  }
  await refreshOwnBalance()
  balanceTimer = window.setInterval(() => {
    void refreshOwnBalance()
  }, 15000)
})

onUnmounted(() => {
  window.clearInterval(timer)
  window.clearInterval(balanceTimer)
})

async function logout() {
  const current = session()
  if (current) {
    await api.post('/auth/logout', { refresh_token: current.refresh_token }).catch(() => undefined)
  }
  clearSession()
  forgetMe()
  clearOwnBalance()
  await router.push('/login')
}

const items = computed(() => {
  const list = [
    { to: '/', label: 'Аукционы', icon: RectangleStackIcon },
    { to: '/campaigns', label: 'Кампании', icon: MegaphoneIcon },
    { to: '/stats', label: 'Статистика', icon: ChartBarIcon },
    { to: '/balance', label: 'Баланс', icon: WalletIcon },
  ]
  if (allowed('finance.full_access')) {
    list.push({ to: '/finance', label: 'Финансы', icon: BanknotesIcon })
  }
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

type DockItem = {
  key: string
  label: string
  title?: string
  icon?: Component
  avatar?: boolean
  to?: string
  href?: string
}

const dockItems = computed<DockItem[]>(() => {
  const list: DockItem[] = items.value.map((item) => ({
    key: item.to,
    label: item.label,
    icon: item.icon,
    to: item.to,
  }))
  list.push({ key: 'profile', label: 'Профиль', avatar: true, to: '/profile' })
  if (managerLink) {
    list.push({
      key: 'manager',
      label: managerName,
      title: `${managerName} @${managerTelegram}`,
      icon: ChatBubbleLeftEllipsisIcon,
      href: managerLink,
    })
  }
  list.push({ key: 'logout', label: 'Выйти', icon: ArrowRightOnRectangleIcon })
  return list
})

watch(
  () => route.path,
  async () => {
    menuOpen.value = false
    await nextTick()
    showActiveDock()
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
@media (max-width: 1023px) {
  .shell-side,
  .nav-open,
  .nav-scrim {
    display: none !important;
  }
}
.app-header__mobile,
.app-header__top {
  display: flex;
  width: 100%;
}
.app-header__mobile {
  flex-direction: column;
  gap: 0.2rem;
}
.app-header__top {
  align-items: center;
  justify-content: space-between;
  min-height: 2.5rem;
}
.app-header__clock {
  margin: 0;
  font-family: var(--font-mono);
  font-size: 0.875rem;
  line-height: 1;
  color: color-mix(in oklab, var(--color-fg) 80%, transparent);
}
.app-header__desktop {
  display: none;
  width: 100%;
  align-items: center;
  gap: 0.75rem;
}
@media (min-width: 1024px) {
  .app-header__mobile {
    display: none;
  }
  .app-header__desktop {
    display: flex;
  }
}
.app-main {
  padding-bottom: calc(1.5rem + env(safe-area-inset-bottom, 0px));
}
@media (max-width: 1023px) {
  .app-main {
    padding-bottom: calc(6.5rem + env(safe-area-inset-bottom, 0px));
  }
}
.app-dock {
  position: fixed;
  z-index: 35;
  right: 0;
  bottom: 0;
  left: 0;
  overflow: visible;
  border-top: 1px solid var(--plane-line);
  background: color-mix(in oklab, var(--color-page) 72%, transparent);
  backdrop-filter: blur(var(--glass-blur)) saturate(1.2);
  -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(1.2);
  padding-bottom: env(safe-area-inset-bottom, 0px);
}
.app-dock__scroll {
  display: flex;
  overflow-x: auto;
  overflow-y: hidden;
  scroll-snap-type: x mandatory;
  scroll-behavior: smooth;
  overscroll-behavior-x: contain;
  touch-action: pan-x;
  scrollbar-width: none;
  background: transparent;
}
.app-dock__scroll::-webkit-scrollbar {
  display: none;
}
.app-dock__item {
  display: flex;
  width: 25%;
  height: 4.25rem;
  flex: 0 0 25%;
  scroll-snap-align: start;
  scroll-snap-stop: always;
  box-sizing: border-box;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.2rem;
  padding: 0.35rem 0.55rem;
  border: 0;
  background: transparent;
  color: color-mix(in oklab, var(--color-fg) 62%, transparent);
  font: inherit;
  text-decoration: none;
  -webkit-tap-highlight-color: transparent;
}
.app-dock__item.is-active {
  color: var(--color-primary);
}
.app-dock__item:active {
  transform: scale(0.96);
}
.app-dock__label {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 0.65rem;
  font-weight: 600;
  line-height: 1.1;
}
</style>
