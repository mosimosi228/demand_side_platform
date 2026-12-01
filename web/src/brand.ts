const fromEnv = (import.meta.env.VITE_PROJECT_NAME || '').trim()

export const projectName = fromEnv || 'MindAd'
