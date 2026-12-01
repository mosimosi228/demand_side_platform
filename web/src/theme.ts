import { computed, ref } from 'vue'

export type Theme = 'light' | 'dark'

const KEY = 'dsp-theme'

function readStored(): Theme | null {
  try {
    const value = localStorage.getItem(KEY)
    if (value === 'light' || value === 'dark') return value
  } catch {
    /* private mode */
  }
  return null
}

function systemTheme(): Theme {
  return window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark'
}

export function readTheme(): Theme {
  return readStored() ?? systemTheme()
}

export function applyTheme(next: Theme) {
  const root = document.documentElement
  root.dataset.theme = next
  root.style.colorScheme = next
  const meta = document.querySelector('meta[name="theme-color"]')
  if (meta) meta.setAttribute('content', next === 'light' ? '#f7f6fa' : '#07061a')
}

export const theme = ref<Theme>('dark')

export const isDark = computed(() => theme.value === 'dark')

export function setTheme(next: Theme) {
  theme.value = next
  applyTheme(next)
  try {
    localStorage.setItem(KEY, next)
  } catch {
    /* private mode */
  }
}

export function toggleTheme() {
  setTheme(theme.value === 'light' ? 'dark' : 'light')
}

export function bootTheme() {
  const next = readTheme()
  theme.value = next
  applyTheme(next)
}
