export function initials(text?: string) {
  const parts = String(text || '')
    .trim()
    .split(/[\s@.\-_]+/)
    .filter(Boolean)
  const letters = (parts[0]?.[0] || '') + (parts[1]?.[0] || parts[0]?.[1] || '')
  return (letters || '?').toUpperCase()
}
