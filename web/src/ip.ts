// compressIPLines turns addresses, CIDRs and inclusive a-b ranges into the shortest CIDR cover.
// A line that is none of those throws that line.
export function compressIPLines(raw: string): string[] {
  const v4: Span[] = []
  const v6: Span[] = []
  for (const rawLine of raw.split('\n')) {
    const line = rawLine.trim()
    if (!line) continue
    const span = parseLine(line)
    if (!span) throw new Error(line)
    if (span.v4) v4.push(span)
    else v6.push(span)
  }
  return [...summarize(v4, 32), ...summarize(v6, 128)]
}

type Span = { v4: boolean; start: bigint; end: bigint }

function parseLine(line: string): Span | null {
  if (line.includes('-')) {
    const parts = line.split('-')
    if (parts.length !== 2) return null
    const start = parseAddr(parts[0].trim())
    const end = parseAddr(parts[1].trim())
    if (!start || !end || start.v4 !== end.v4 || start.n > end.n) return null
    return { v4: start.v4, start: start.n, end: end.n }
  }
  if (line.includes('/')) {
    const slash = line.lastIndexOf('/')
    const addr = parseAddr(line.slice(0, slash).trim())
    const bits = Number(line.slice(slash + 1).trim())
    const width = addr?.v4 ? 32 : 128
    if (!addr || !Number.isInteger(bits) || bits < 0 || bits > width) return null
    const host = BigInt(width - bits)
    const size = 1n << host
    const mask = size - 1n
    const start = addr.n & ~mask
    return { v4: addr.v4, start, end: start + size - 1n }
  }
  const addr = parseAddr(line)
  if (!addr) return null
  return { v4: addr.v4, start: addr.n, end: addr.n }
}

function parseAddr(raw: string): { v4: boolean; n: bigint } | null {
  if (!raw || raw.includes('%')) return null
  if (raw.includes('.') && !raw.includes(':')) {
    const n = parseV4(raw)
    return n === null ? null : { v4: true, n }
  }
  const n = parseV6(raw)
  if (n === null) return null
  const mapped = 0xffffn << 32n
  if ((n >> 32n) === mapped) return null
  return { v4: false, n }
}

function parseV4(raw: string): bigint | null {
  const parts = raw.split('.')
  if (parts.length !== 4) return null
  let n = 0n
  for (const part of parts) {
    if (!/^(0|[1-9]\d*)$/.test(part)) return null
    const value = Number(part)
    if (value > 255) return null
    n = (n << 8n) + BigInt(value)
  }
  return n
}

function parseV6(raw: string): bigint | null {
  const halves = raw.split('::')
  if (halves.length > 2) return null
  const head = expand(halves[0] ? halves[0].split(':') : [])
  const tail = expand(halves.length === 2 && halves[1] ? halves[1].split(':') : [])
  if (!head || !tail) return null
  if (halves.length === 1) {
    if (head.length !== 8) return null
    return pack(head)
  }
  const missing = 8 - head.length - tail.length
  if (missing < 1) return null
  return pack([...head, ...Array(missing).fill(0n), ...tail])
}

function expand(groups: string[]): bigint[] | null {
  const out: bigint[] = []
  for (let i = 0; i < groups.length; i++) {
    const group = groups[i]
    if (group.includes('.')) {
      if (i !== groups.length - 1) return null
      const v4 = parseV4(group)
      if (v4 === null) return null
      out.push((v4 >> 16n) & 0xffffn, v4 & 0xffffn)
      continue
    }
    if (!/^[0-9a-fA-F]{1,4}$/.test(group)) return null
    out.push(BigInt(parseInt(group, 16)))
  }
  return out
}

function pack(groups: bigint[]): bigint {
  let n = 0n
  for (const group of groups) n = (n << 16n) + group
  return n
}

function summarize(spans: Span[], bits: number): string[] {
  if (!spans.length) return []
  const ordered = [...spans].sort((a, b) => (a.start < b.start ? -1 : a.start > b.start ? 1 : 0))
  const merged: Span[] = [{ ...ordered[0] }]
  for (const span of ordered.slice(1)) {
    const last = merged[merged.length - 1]
    if (span.start <= last.end + 1n) {
      if (span.end > last.end) last.end = span.end
      continue
    }
    merged.push({ ...span })
  }
  const out: string[] = []
  for (const span of merged) {
    let ip = span.start
    const endEx = span.end + 1n
    while (ip < endEx) {
      let nbits = trailingZeros(ip, bits)
      const spanBits = bitLength(endEx - ip) - 1
      if (spanBits < nbits) nbits = spanBits
      const prefix = bits - nbits
      const start = ip & ~((1n << BigInt(bits - prefix)) - 1n)
      out.push(bits === 32 ? `${formatV4(start)}/${prefix}` : `${formatV6(start)}/${prefix}`)
      ip += 1n << BigInt(nbits)
    }
  }
  return out
}

function trailingZeros(n: bigint, bits: number): number {
  if (n === 0n) return bits
  let count = 0
  while (count < bits && (n & 1n) === 0n) {
    n >>= 1n
    count++
  }
  return count
}

function bitLength(n: bigint): number {
  let count = 0
  while (n > 0n) {
    n >>= 1n
    count++
  }
  return count
}

function formatV4(n: bigint): string {
  return [24, 16, 8, 0].map((shift) => Number((n >> BigInt(shift)) & 255n)).join('.')
}

function formatV6(n: bigint): string {
  const groups: string[] = []
  for (let i = 0; i < 8; i++) groups.push(((n >> BigInt((7 - i) * 16)) & 0xffffn).toString(16))
  let best = -1
  let bestLen = 0
  for (let i = 0; i < 8; ) {
    if (groups[i] !== '0') {
      i++
      continue
    }
    let j = i
    while (j < 8 && groups[j] === '0') j++
    if (j - i > bestLen) {
      best = i
      bestLen = j - i
    }
    i = j
  }
  if (bestLen < 2) return groups.join(':')
  return `${groups.slice(0, best).join(':')}::${groups.slice(best + bestLen).join(':')}`
}
