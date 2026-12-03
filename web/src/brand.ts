const fromEnv = (import.meta.env.VITE_PROJECT_NAME || '').trim()

export const projectName = fromEnv || 'MindAd'

export const managerName = (import.meta.env.VITE_MANAGER_NAME || '').trim()

export const managerTelegram = (import.meta.env.VITE_MANAGER_TELEGRAM || '').trim().replace(/^@/, '')

export const managerLink = managerName && managerTelegram ? `https://t.me/${managerTelegram}` : ''
