import { api } from '@/api/client'

const cache = new Map<string, Promise<string>>()

// previewURL возвращает адрес, который браузер может показать.
// Чужой URL забирается через API: иначе Chrome режет ответ ORB.
export function previewURL(url: string): Promise<string> {
	const raw = url.trim()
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
		const own = localMedia(src)
		if (own) {
			if (own !== src) next = next.split(`src="${src}"`).join(`src="${own}"`)
			continue
		}
		const local = await previewURL(src)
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
	const raw = url.trim()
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
