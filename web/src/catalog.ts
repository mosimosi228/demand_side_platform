import type { AssetKind, CampaignTarget, Format, LimitType } from '@/api/types'

export const FORMATS: Format[] = ['url', 'video', 'native', 'display']
export const AUCTION_TYPES = ['pmp', 'oa', 'pg'] as const
export const STATUSES = ['active', 'inactive', 'blocked', 'moderated', 'deleted'] as const
export const PAYMENTS = ['per_show', 'per_click'] as const
export const ROTATIONS = ['random', 'weight', 'ctr_based'] as const
export const TABS = ['redirect_302', 'intermediate_page'] as const
export const LIMITS: LimitType[] = ['money_day', 'show_day', 'click_day', 'money_all', 'click_all', 'show_all']
export interface CategoryOption {
  code: string
  name: string
}

export const CATEGORY_OPTIONS: CategoryOption[] = [
  { code: 'IAB2', name: 'Авто' },
  { code: 'IAB3', name: 'Бизнес' },
  { code: 'IAB7', name: 'Здоровье и фитнес' },
  { code: 'IAB8', name: 'Еда и напитки' },
  { code: 'IAB9', name: 'Хобби' },
  { code: 'IAB12', name: 'Новости' },
  { code: 'IAB13', name: 'Личные финансы' },
  { code: 'IAB14', name: 'Общество' },
  { code: 'IAB15', name: 'Наука' },
  { code: 'IAB16', name: 'Животные' },
  { code: 'IAB17', name: 'Спорт' },
  { code: 'IAB18', name: 'Мода' },
  { code: 'IAB19', name: 'Технологии' },
  { code: 'IAB24', name: 'Без категории' },
  { code: 'IAB25-3', name: 'Порно' },
]

export function categoryLabel(code: string): string {
  const found = CATEGORY_OPTIONS.find((item) => item.code === code)
  return found ? `${found.code} · ${found.name}` : code
}

export function categoryList(codes: string[] | null | undefined): string {
  if (!codes?.length) return '—'
  return codes.map(categoryLabel).join(', ')
}

export const ASSET_KINDS: AssetKind[] = [
  'title',
  'text',
  'sponsored',
  'cta',
  'rating',
  'likes',
  'downloads',
  'price',
  'sale_price',
  'phone',
  'address',
  'display_url',
  'html',
  'icon',
  'image',
  'video',
]

export const TEXT_KINDS = new Set<AssetKind>([
  'title',
  'text',
  'sponsored',
  'cta',
  'price',
  'sale_price',
  'phone',
  'address',
  'display_url',
  'html',
])
export const NUMBER_KINDS = new Set<AssetKind>(['rating', 'likes', 'downloads'])
export const IMAGE_KINDS = new Set<AssetKind>(['icon', 'image'])

export function dimensionsFor(format: Format): string[] {
  return targetDimensions(format).map((item) => item.key)
}

export const FORMAT_LABEL: Record<Format, string> = {
  url: 'URL',
  video: 'Video',
  native: 'Native',
  display: 'Display',
}

export const TYPE_LABEL: Record<string, string> = {
  pmp: 'PMP',
  oa: 'Open auction',
  pg: 'Programmatic guaranteed',
}

export function canPause(status: string) {
  return status === 'active' || status === 'inactive'
}

export function pauseLabel(status: string) {
  return status === 'active' ? 'Пауза' : 'Запустить'
}

export function pausedStatus(status: string): 'active' | 'inactive' {
  return status === 'active' ? 'inactive' : 'active'
}

export function statusChoices(current: string, moderate: boolean, creating: boolean) {
  if (creating) return ['moderated'] as const
  if (moderate) return ['active', 'inactive', 'blocked', 'moderated'] as const
  if (current === 'active' || current === 'inactive') return ['active', 'inactive'] as const
  return [current || 'moderated'] as const
}

export function statusFieldLocked(current: string, moderate: boolean, creating: boolean) {
  if (creating || moderate) return creating
  return current !== 'active' && current !== 'inactive'
}

export const STATUS_LABEL: Record<string, string> = {
  active: 'Активен',
  inactive: 'Выключен',
  blocked: 'Заблокирован',
  deleted: 'Удалён',
  moderated: 'На модерации',
}

export const PAYMENT_LABEL: Record<string, string> = {
  per_show: 'За показ',
  per_click: 'За клик',
}

export const ROTATION_LABEL: Record<string, string> = {
  random: 'Случайно',
  weight: 'По весу',
  ctr_based: 'По CTR',
}

export const TAB_LABEL: Record<string, string> = {
  redirect_302: 'Редирект 302',
  intermediate_page: 'Промежуточная страница',
}

export type TargetOption = { id: number; name: string }

const TARGET_LABEL_SEP = ' · '

export function targetOptionParts(option: TargetOption): { code: string; name: string } {
  const cut = option.name.indexOf(TARGET_LABEL_SEP)
  if (cut > 0) {
    return { code: option.name.slice(0, cut), name: option.name.slice(cut + TARGET_LABEL_SEP.length) }
  }
  return { code: String(option.id), name: option.name }
}

export function targetOptionLabel(option: TargetOption): string {
  const { code, name } = targetOptionParts(option)
  if (!name || name === code) return code
  return `${code}${TARGET_LABEL_SEP}${name}`
}

export type TargetDimension = {
  key: string
  label: string
  hint: string
  formats: Format[]
  options: TargetOption[]
}

const NET: TargetOption[] = [
  { id: 1, name: 'Мобильная сеть' },
  { id: 0, name: 'Wi‑Fi или провод' },
]
const ADDR: TargetOption[] = [
  { id: 1, name: 'IPv6' },
  { id: 0, name: 'IPv4' },
]
const INVENTORY: TargetOption[] = [
  { id: 1, name: 'In-app' },
  { id: 0, name: 'In-web' },
]
const ALL: Format[] = ['url', 'video', 'native', 'display']

export const AD_POSITIONS: TargetOption[] = [
  { id: 0, name: 'Неизвестно' },
  { id: 1, name: 'В верхней части страницы' },
  { id: 2, name: 'Закреплена на месте' },
  { id: 3, name: 'Ниже первого экрана' },
  { id: 4, name: 'В шапке страницы' },
  { id: 5, name: 'В подвале страницы' },
  { id: 6, name: 'В боковой колонке' },
  { id: 7, name: 'На весь экран' },
  { id: 8, name: 'На часть экрана' },
  { id: 9, name: 'В левом верхнем углу' },
  { id: 10, name: 'В правом верхнем углу' },
  { id: 11, name: 'Рамка вокруг содержимого' },
  { id: 12, name: 'Два блока рядом' },
  { id: 13, name: 'Два блока на фоне' },
  { id: 14, name: 'В левом нижнем углу' },
  { id: 15, name: 'В правом нижнем углу' },
  { id: 16, name: 'Буквой Г' },
  { id: 17, name: 'Перевёрнутой буквой Г' },
]

export const VIDEO_PLACEMENTS: TargetOption[] = [
  { id: 1, name: 'Внутри видео' },
  { id: 2, name: 'В баннере' },
  { id: 3, name: 'В статье' },
  { id: 4, name: 'В ленте' },
  { id: 5, name: 'На весь экран' },
]

export const VIDEO_LINEAR: TargetOption[] = [
  { id: 1, name: 'Linear' },
  { id: 2, name: 'Non-linear' },
]
const NONE: TargetOption[] = []

export const TARGET_DIMENSIONS: TargetDimension[] = [
  { key: 'country', label: 'Страна', hint: 'Гео по стране', formats: ALL, options: NONE },
  { key: 'isp', label: 'ISP', hint: 'Интернет-провайдер', formats: ALL, options: NONE },
  { key: 'carrier', label: 'Оператор', hint: 'Мобильный оператор', formats: ALL, options: NONE },
  { key: 'is_mobile_network', label: 'Тип сети', hint: 'Мобильная сеть или Wi‑Fi / провод', formats: ALL, options: NET },
  { key: 'os', label: 'ОС', hint: 'Операционная система', formats: ALL, options: NONE },
  { key: 'os_version', label: 'Версия ОС', hint: 'Версия операционной системы', formats: ALL, options: NONE },
  { key: 'client', label: 'Браузер', hint: '(App) — реклама в приложении, (Webview) — встроенный браузер приложения, (Browser) — обычный браузер. Признак webview присылает биржа', formats: ALL, options: NONE },
  {
    key: 'device_type',
    label: 'Тип устройства',
    hint: 'Телефон, компьютер, ТВ',
    formats: ALL,
    options: [
      { id: 1, name: 'Телефон или планшет' },
      { id: 2, name: 'Компьютер' },
      { id: 3, name: 'Smart TV' },
      { id: 4, name: 'Телефон' },
      { id: 5, name: 'Планшет' },
      { id: 6, name: 'Подключённое устройство' },
      { id: 7, name: 'ТВ-приставка' },
    ],
  },
  { key: 'device_model', label: 'Модель', hint: 'Модель устройства', formats: ALL, options: NONE },
  { key: 'device_lang', label: 'Язык', hint: 'Язык устройства', formats: ALL, options: NONE },
  { key: 'is_ipv6', label: 'IPv6', hint: 'IPv6 или IPv4', formats: ALL, options: ADDR },
  { key: 'is_in_app', label: 'In-app / In-web', hint: 'Пусто — и приложения, и сайты', formats: ALL, options: INVENTORY },
  { key: 'client_version', label: 'Версия браузера', hint: 'Версия клиента', formats: ALL, options: NONE },
  {
    key: 'context',
    label: 'Context',
    hint: 'Контекст нативного блока',
    formats: ['native'],
    options: [
      { id: 1, name: 'Рядом с материалом' },
      { id: 2, name: 'В социальной сети' },
      { id: 3, name: 'Рядом с товаром' },
    ],
  },
  {
    key: 'plcmttype',
    label: 'Placement type',
    hint: 'Как встроен нативный блок',
    formats: ['native'],
    options: [
      { id: 1, name: 'В ленте' },
      { id: 2, name: 'Отдельная карточка' },
      { id: 3, name: 'В стороне от текста' },
      { id: 4, name: 'В рекомендациях' },
    ],
  },
]

export function targetDimensions(format: Format): TargetDimension[] {
  return TARGET_DIMENSIONS.filter((item) => item.formats.includes(format))
}

export function campaignBuysInApp(targets: CampaignTarget[] | undefined): boolean {
  const rows = (targets || []).filter((item) => item.dimension === 'is_in_app')
  if (!rows.length) return true
  const excluded = rows.filter((item) => item.is_exclude)
  if (excluded.length) return !excluded.some((item) => item.target_flag === 1)
  return rows.some((item) => item.target_flag === 1)
}

export const LIST_TYPES: { key: string; label: string; hint: string; placeholder: string }[] = [
  {
    key: 'ip',
    label: 'IP',
    hint: 'IP, CIDR или диапазон a-b, каждый с новой строки. Диапазоны сжимаются в CIDR.',
    placeholder: '1.2.3.4 или 10.0.0.0-10.0.0.255',
  },
  {
    key: 'site',
    label: 'Площадки',
    hint: 'ID сайта или приложения, каждый с новой строки.',
    placeholder: 'ID площадки',
  },
  {
    key: 'spot',
    label: 'Споты',
    hint: 'ID места показа, каждый с новой строки.',
    placeholder: 'ID спота',
  },
  {
    key: 'domain',
    label: 'Домены',
    hint: 'Домен, например example.com. Поддомен входит в домен.',
    placeholder: 'example.com',
  },
  {
    key: 'source',
    label: 'Источники',
    hint: '',
    placeholder: 'Источник',
  },
  {
    key: 'bundle',
    label: 'Bundle',
    hint: 'Идентификатор приложения (app.bundle), каждый с новой строки. Только для in-app.',
    placeholder: 'com.example.app',
  },
  {
    key: 'keyword',
    label: 'Ключевые слова',
    hint: 'Слово целиком, каждое с новой строки. Достаточно одного совпадения с keywords или kwarray запроса.',
    placeholder: 'sport',
  },
]

export const LIMIT_LABEL: Record<string, string> = {
  money_day: 'Деньги / день',
  show_day: 'Показы / день',
  click_day: 'Клики / день',
  money_all: 'Деньги / всего',
  click_all: 'Клики / всего',
  show_all: 'Показы / всего',
}

export function limitAmount(kind: string, value: number): string {
  if (kind.startsWith('money_')) return money(value)
  return String(Math.round(value))
}

export function limitUsageLine(kind: string, used: number, held: number): string {
  return `произошло ${limitAmount(kind, used)} · на удержании ${limitAmount(kind, held)}`
}

export const EVENT_LABEL: Record<number, string> = {
  1: '1 · impression',
  2: '2 · viewable MRC50',
  3: '3 · viewable MRC100',
  4: '4 · viewable video 50',
}

export const METHOD_LABEL: Record<number, string> = {
  1: '1 · image',
  2: '2 · js',
}

export function ctrPercent(value: number | null | undefined): string {
  const amount = Number(value)
  const ratio = Number.isFinite(amount) ? amount : 0
  return `${(ratio * 100).toFixed(2)}%`
}

export function money(value: number | null | undefined): string {
  const amount = Number(value)
  const n = Number.isFinite(amount) ? amount : 0
  if (n === 0) return '0.0000$'
  let digits = 4
  let shown = n.toFixed(digits)
  while (Number(shown) === 0 && digits < 9) {
    digits += 1
    shown = n.toFixed(digits)
  }
  return `${shown}$`
}

export function bidStepError(value: number): string {
  if (!Number.isFinite(value) || value < 0.001) return 'Ставка не ниже 0.0010 CPM, шаг 0.0001.'
  const scaled = value * 10000
  if (Math.abs(scaled - Math.round(scaled)) > 1e-6) return 'Шаг ставки 0.0001.'
  return ''
}

export function titleOf(title: string | null | undefined, fallback = 'Без названия'): string {
  return title?.trim() ? title : fallback
}

export function campaignKind(format: Format): string {
  if (format === 'display') return 'Banner'
  if (format === 'video') return 'Video'
  if (format === 'native') return 'Native'
  if (format === 'url') return 'URL'
  return 'Campaign'
}

export function auctionDefaultTitle(format: Format, n: number): string {
  return `${campaignKind(format)} Auction #${n}`
}

export function placeByCreated<T extends { id: string; created_at: string }>(rows: T[], self?: { id: string; created_at: string }): number {
  const list = self ? rows.filter((row) => row.id !== self.id) : rows
  if (!self) return list.length + 1
  const all = [...list, self]
  all.sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at) || a.id.localeCompare(b.id))
  const index = all.findIndex((row) => row.id === self.id)
  return index >= 0 ? index + 1 : all.length
}

export function when(iso: string | null | undefined): string {
  if (!iso) return '—'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getDate())}.${pad(date.getMonth() + 1)}.${date.getFullYear()} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function splitList(raw: string): string[] {
  return raw
    .split(/[\n,]/)
    .map((item) => item.trim())
    .filter(Boolean)
}

export function fromRfc3339(iso: string | null | undefined): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function toRfc3339(local: string): string {
  const date = new Date(local)
  if (Number.isNaN(date.getTime())) return ''
  return date.toISOString()
}

export function nowLocal(): string {
  const date = new Date()
  date.setSeconds(0, 0)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export type AdSize = { w: number; h: number; name: string }

export const IAB_BANNER_SIZES: AdSize[] = [
  { w: 300, h: 250, name: 'Medium Rectangle' },
  { w: 336, h: 280, name: 'Large Rectangle' },
  { w: 728, h: 90, name: 'Leaderboard' },
  { w: 970, h: 90, name: 'Super Leaderboard' },
  { w: 970, h: 250, name: 'Billboard' },
  { w: 160, h: 600, name: 'Wide Skyscraper' },
  { w: 120, h: 600, name: 'Skyscraper' },
  { w: 300, h: 600, name: 'Half Page' },
  { w: 320, h: 50, name: 'Mobile Leaderboard' },
  { w: 320, h: 100, name: 'Large Mobile Banner' },
  { w: 300, h: 50, name: 'Mobile Banner' },
  { w: 300, h: 100, name: 'Large Mobile' },
  { w: 468, h: 60, name: 'Banner' },
  { w: 250, h: 250, name: 'Square' },
  { w: 300, h: 500, name: 'Portrait' },
  { w: 900, h: 250, name: 'Wide Billboard' },
]

export const IAB_VIDEO_SIZES: AdSize[] = [
  { w: 1920, h: 1080, name: 'Full HD' },
  { w: 1280, h: 720, name: 'HD' },
  { w: 854, h: 480, name: 'SD' },
  { w: 640, h: 360, name: '360p' },
  { w: 1080, h: 1080, name: 'Square' },
  { w: 720, h: 1280, name: 'Vertical HD' },
  { w: 1080, h: 1920, name: 'Vertical Full HD' },
]

export function adSizeKey(size: AdSize) {
  return `${size.w}x${size.h}`
}

export function findAdSize(key: string, sizes: AdSize[]): AdSize {
  return sizes.find((item) => adSizeKey(item) === key) || sizes[0]
}

export function nearestAdSize(width: number, height: number, sizes: AdSize[]): AdSize {
  const ratio = width / Math.max(height, 1)
  let best = sizes[0]
  let score = Number.POSITIVE_INFINITY
  for (const size of sizes) {
    const next =
      Math.abs(Math.log((ratio || 1) / (size.w / size.h))) * 5 +
      Math.abs(Math.log((width * height) / (size.w * size.h)))
    if (next < score) {
      score = next
      best = size
    }
  }
  return best
}

export function parseJson(raw: string): unknown {
  const text = raw.trim()
  if (!text) return null
  return JSON.parse(text)
}
