import { ref } from 'vue'

export const profileZone = ref('Europe/Moscow')

export function setProfileZone(zone: string) {
  if (zone) profileZone.value = zone
}

export function clockLabel(zone: string, now = new Date()): string {
  const parts = new Intl.DateTimeFormat('ru-RU', {
    timeZone: zone || 'Europe/Moscow',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(now)
  const hour = parts.find((part) => part.type === 'hour')?.value ?? '00'
  const minute = parts.find((part) => part.type === 'minute')?.value ?? '00'
  const second = parts.find((part) => part.type === 'second')?.value ?? '00'
  return `${hour}:${minute}:${second}`
}

export function zoneOffset(zone: string, now = new Date()): string {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: zone || 'UTC',
    timeZoneName: 'shortOffset',
  }).formatToParts(now)
  return parts.find((part) => part.type === 'timeZoneName')?.value || zone
}
