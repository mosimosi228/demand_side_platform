import { ref } from 'vue'
import { api } from '@/api/client'
import { loadMediaConfig } from '@/api/preview'

export type Me = {
  id: string
  email: string
  email_verified: boolean
  username: string
  role: string
  status: string
  permissions: string[]
  public_origin?: string
}

const me = ref<Me | null>(null)
let loading: Promise<void> | null = null

export function currentMe() {
  return me
}

export function allowed(permission: string) {
  return me.value?.permissions.includes(permission) ?? false
}

export function allowedAny(...permissions: string[]) {
  return permissions.some((permission) => allowed(permission))
}

export function isAdmin() {
  return me.value?.role === 'admin'
}

export function ensureMe() {
  if (me.value) return Promise.resolve()
  if (!loading) {
    loading = api
      .get<Me>('/auth/me')
      .then(async ({ data }) => {
        me.value = { ...data, permissions: data.permissions ?? [] }
        await loadMediaConfig()
      })
      .finally(() => {
        loading = null
      })
  }
  return loading
}

export function patchMe(part: Partial<Me>) {
  if (me.value) me.value = { ...me.value, ...part }
}

export function forgetMe() {
  me.value = null
  loading = null
}
