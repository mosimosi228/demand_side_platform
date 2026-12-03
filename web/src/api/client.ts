import axios, { type InternalAxiosRequestConfig } from 'axios'

declare module 'axios' {
  interface AxiosRequestConfig {
    silent?: boolean
  }
  interface InternalAxiosRequestConfig {
    retried?: boolean
  }
}
import { useToast } from 'vue-toast-notification'
import { clearSession, saveSession, session, type Session } from '@/api/session'

const toast = useToast()

const host = (import.meta.env.VITE_DSP_API_HOST || '').replace(/\/$/, '')

export const api = axios.create({
  baseURL: host ? `${host}/api/v1` : '/api/v1',
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((config) => {
  const current = session()
  if (current?.access_token) {
    config.headers.Authorization = `Bearer ${current.access_token}`
  }
  return config
})

let refreshing: Promise<string | null> | null = null

function refreshAccess() {
  const current = session()
  if (!current) return Promise.resolve(null)
  if (!refreshing) {
    refreshing = axios
      .post<Session>(`${api.defaults.baseURL}/auth/refresh`, { refresh_token: current.refresh_token })
      .then(({ data }) => {
        saveSession(data)
        return data.access_token
      })
      .catch(() => {
        clearSession()
        return null
      })
      .finally(() => {
        refreshing = null
      })
  }
  return refreshing
}

function authCall(url?: string) {
  return (
    url?.includes('/auth/login') ||
    url?.includes('/auth/register') ||
    url?.includes('/auth/refresh') ||
    url?.includes('/auth/google') ||
    url?.includes('/auth/providers')
  )
}

api.interceptors.response.use(
  (res) => res,
  async (err) => {
    const config = err.config as InternalAxiosRequestConfig | undefined
    if (err.response?.status === 401 && config && !config.retried && !authCall(config.url)) {
      config.retried = true
      const token = await refreshAccess()
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
        return api(config)
      }
      if (!location.pathname.startsWith('/login') && !location.pathname.startsWith('/register')) {
        location.assign('/login')
      }
      return Promise.reject(err)
    }
    if (config?.silent && (err.response?.status === 400 || err.response?.status === 404)) return Promise.reject(err)
    const data = err.response?.data
    const msg = data?.error || data?.status || err.message || 'Ошибка запроса'
    toast.error(String(msg), { position: 'top-right' })
    return Promise.reject(err)
  },
)
