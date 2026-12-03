export const HOURS = 168
const DAYS = 7
const DAY_HOURS = 24

function chars(mask: string): string[] {
  const raw = (mask || '').slice(0, HOURS)
  return (raw + '0'.repeat(HOURS)).slice(0, HOURS).split('')
}

export function toggleCell(mask: string, index: number): string {
  const next = chars(mask)
  if (index < 0 || index >= HOURS) return next.join('')
  next[index] = next[index] === '1' ? '0' : '1'
  return next.join('')
}

export function paintCell(mask: string, index: number, on: boolean): string {
  const next = chars(mask)
  if (index < 0 || index >= HOURS) return next.join('')
  next[index] = on ? '1' : '0'
  return next.join('')
}

export function toggleDay(mask: string, day: number): string {
  const next = chars(mask)
  const start = day * DAY_HOURS
  let any = false
  for (let hour = 0; hour < DAY_HOURS; hour++) {
    if (next[start + hour] === '1') any = true
  }
  const bit = any ? '0' : '1'
  for (let hour = 0; hour < DAY_HOURS; hour++) next[start + hour] = bit
  return next.join('')
}

export function toggleHour(mask: string, hour: number): string {
  const next = chars(mask)
  let any = false
  for (let day = 0; day < DAYS; day++) {
    if (next[day * DAY_HOURS + hour] === '1') any = true
  }
  const bit = any ? '0' : '1'
  for (let day = 0; day < DAYS; day++) next[day * DAY_HOURS + hour] = bit
  return next.join('')
}

export function setAll(on: boolean): string {
  return (on ? '1' : '0').repeat(HOURS)
}

export function countOn(mask: string): number {
  return chars(mask).filter((bit) => bit === '1').length
}
