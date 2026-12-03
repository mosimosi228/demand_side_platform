import { api } from '@/api/client'

export type CredentialState = {
  password: boolean
  totp: string
}

export type TotpSetup = {
  secret: string
  otpauth: string
}

export type AccountProfile = {
  username: string
  telegram: string
  whatsapp: string
}

const host = (import.meta.env.VITE_DSP_API_HOST || '').replace(/\/$/, '')

export function googleStartURL() {
  return host ? `${host}/api/v1/auth/google` : '/api/v1/auth/google'
}

export const account = {
  providers: () => api.get<{ google: boolean }>('/auth/providers').then((r) => r.data),
  credentials: () => api.get<CredentialState>('/auth/credentials').then((r) => r.data),
  get: () => api.get<AccountProfile>('/auth/account').then((r) => r.data),
  save: (body: { username: string; telegram: string | null; whatsapp: string | null }) =>
    api.post<AccountProfile>('/auth/account', body).then((r) => r.data),
  changePassword: (currentPassword: string, password: string) =>
    api.post('/auth/password', { current_password: currentPassword, password }),
  firstPassword: (password: string) => api.post('/auth/password/first', { password }),
  startTotp: (currentPassword: string) =>
    api.post<TotpSetup>('/auth/totp/start', { current_password: currentPassword }).then((r) => r.data),
  confirmTotp: (code: string) => api.post<CredentialState>('/auth/totp/confirm', { code }).then((r) => r.data),
  disableTotp: (code: string) => api.post<CredentialState>('/auth/totp/disable', { code }).then((r) => r.data),
  sendEmail: () => api.post('/auth/email/send'),
  confirmEmail: (token: string) =>
    api.post<{ status: string }>('/email/confirm', { token }, { silent: true }).then((r) => r.data),
  google: (code: string, state: string) =>
    api.post('/auth/google', { code, state }, { withCredentials: true }),
}
