const key = 'dsp.session'

export type Session = {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
}

export function session(): Session | null {
  const raw = localStorage.getItem(key)
  if (!raw) return null
  try {
    const parsed = JSON.parse(raw) as Session
    if (!parsed.access_token || !parsed.refresh_token) return null
    return parsed
  } catch {
    return null
  }
}

export function saveSession(next: Session) {
  localStorage.setItem(key, JSON.stringify(next))
}

export function clearSession() {
  localStorage.removeItem(key)
}
