import { ref } from 'vue'
import { api } from '@/api/client'
import { demand } from '@/api/demand'

const cache = new Map<string, Promise<string>>()

const cdnBase = ref('')
let configLoaded = false
let configLoad: Promise<void> | null = null

// loadMediaConfig один раз читает публичную базу CDN.
// Ошибка оставляет базу пустой: ключ cdn:// в превью не раскрывается.
export function loadMediaConfig(): Promise<void> {
	if (configLoaded) return Promise.resolve()
	if (!configLoad) {
		configLoad = demand
			.mediaConfig()
			.then((res) => {
				cdnBase.value = (res.data.cdn_base || '').replace(/\/$/, '')
				configLoaded = true
			})
			.catch(() => {})
			.finally(() => {
				configLoad = null
			})
	}
	return configLoad
}

// resolveMedia превращает cdn://key в ссылку CDN. Остальное возвращает как есть.
export function resolveMedia(url: string): string {
	const raw = url.trim()
	if (!raw.toLowerCase().startsWith('cdn://')) return raw
	if (!cdnBase.value) return ''
	return `${cdnBase.value}/${raw.slice(6).replace(/^\/+/, '')}`
}

// previewURL возвращает адрес, который браузер может показать.
// Чужой URL забирается через API: иначе Chrome режет ответ ORB.
export function previewURL(url: string): Promise<string> {
	const raw = resolveMedia(url)
	const local = localMedia(raw)
	if (!raw || local) return Promise.resolve(local || raw)
	const hit = cache.get(raw)
	if (hit) return hit
	const load = api
		.get<Blob>('/remote-image', { params: { url: raw }, responseType: 'blob', silent: true })
		.then((res) => URL.createObjectURL(res.data))
		.catch(() => raw)
	cache.set(raw, load)
	return load
}

export async function inlineRemoteImages(html: string): Promise<string> {
	const found = [...html.matchAll(/\ssrc="([^"]+)"/g)].map((item) => item[1])
	let next = html
	for (const src of found) {
		const resolved = resolveMedia(src)
		if (!resolved) {
			next = next.split(`src="${src}"`).join('src=""')
			continue
		}
		const own = localMedia(resolved)
		if (own) {
			if (own !== src) next = next.split(`src="${src}"`).join(`src="${own}"`)
			continue
		}
		const local = await previewURL(resolved)
		if (!local.startsWith('blob:')) continue
		const data = await blobToData(local)
		next = next.split(`src="${src}"`).join(`src="${data}"`)
	}
	return next
}

function blobToData(blobURL: string) {
	return fetch(blobURL)
		.then((res) => res.blob())
		.then(
			(blob) =>
				new Promise<string>((resolve, reject) => {
					const reader = new FileReader()
					reader.onload = () => resolve(String(reader.result || ''))
					reader.onerror = () => reject(reader.error)
					reader.readAsDataURL(blob)
				}),
		)
}

// absoluteMedia делает адрес файла абсолютным на текущем origin.
// Чужой URL возвращает как есть.
export function absoluteMedia(url: string): string {
	const raw = resolveMedia(url)
	if (!raw) return ''
	const local = localMedia(raw)
	if (local.startsWith('/media/')) return new URL(local, location.origin).href
	return local || raw
}

function localMedia(url: string) {
	if (url.startsWith('blob:') || url.startsWith('data:') || url.startsWith('/media/')) return url
	try {
		const parsed = new URL(url, location.origin)
		if (parsed.pathname.startsWith('/media/')) return parsed.pathname + parsed.search
		if (parsed.origin === location.origin) return url
	} catch {
		return ''
	}
	return ''
}
