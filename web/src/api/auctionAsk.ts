import { patchMe, type Me } from '@/api/access'
import { api } from '@/api/client'

export async function auctionAskURL(format: string, id: string): Promise<string> {
  const { data } = await api.get<Me>('/auth/me')
  const origin = (data.public_origin || '').replace(/\/$/, '')
  if (!origin) throw new Error('public origin')
  patchMe({ public_origin: origin })
  return `${origin}/${format}/ask/${id}`
}
