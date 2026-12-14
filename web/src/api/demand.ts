import { api } from './client'
import type {
  Auction,
  AuctionUser,
  BudgetSnapshot,
  BuyCheck,
  Campaign,
  CampaignPrice,
  CampaignSchedule,
  CampaignAuction,
  CampaignLimit,
  CampaignList,
  CampaignTarget,
  AuctionTestResult,
  TargetDictionaryRow,
  TargetLists,
  Creative,
  DisplaySettings,
  NativeAsset,
  NativeAssetType,
  NativeEventtracker,
  NativeSettings,
  Page,
  Person,
  FinanceBalance,
  ProfileSettings,
  Source,
  StatsPage,
  URLSettings,
  VideoSettings,
  VideoVastInspect,
} from './types'

export function rows<T>(page: Page<T> | null | undefined): T[] {
  return page?.lists ?? []
}

export async function allPages<T>(load: (page: number) => Promise<Page<T>>): Promise<T[]> {
  const first = await load(1)
  const items = [...rows(first)]
  const limit = first.limit || items.length || 1
  const pages = Math.ceil((first.total || 0) / limit)
  for (let page = 2; page <= pages; page++) {
    items.push(...rows(await load(page)))
  }
  return items
}

export const demand = {
  mediaConfig: () => api.get<{ cdn_base: string }>('/media-config'),
  uploads: {
    create: (file: File) => {
      const body = new FormData()
      body.append('file', file)
      return api
        .post<{ url: string; mime: string }>('/uploads', body, {
          headers: { 'Content-Type': 'multipart/form-data' },
          transformRequest: [
            (data, headers) => {
              if (headers) delete headers['Content-Type']
              return data
            },
          ],
        })
        .then((r) => r.data)
    },
  },
  auctions: {
    list: (page = 1, limit = 50, params: Record<string, string | undefined> = {}) =>
      api.get<Page<Auction>>('/auctions', { params: { page, limit, ...params } }).then((r) => r.data),
    get: (id: string) => api.get<Auction>(`/auctions/${id}`).then((r) => r.data),
    create: (body: Record<string, unknown>) => api.post<Auction>('/auctions', body).then((r) => r.data),
    update: (id: string, body: Record<string, unknown>) => api.put<Auction>(`/auctions/${id}`, body).then((r) => r.data),
    remove: (id: string) => api.delete(`/auctions/${id}`),
    test: (id: string, body: Record<string, unknown>) =>
      api.post<AuctionTestResult>(`/auctions/${id}/test`, body).then((r) => r.data),
    users: (id: string, page = 1, limit = 50) =>
      api.get<Page<AuctionUser>>(`/auctions/${id}/users`, { params: { page, limit } }).then((r) => r.data),
    addUser: (id: string, userId: string) => api.post(`/auctions/${id}/users`, { user_id: userId }),
    removeUser: (id: string, userId: string) => api.delete(`/auctions/${id}/users/${userId}`),
  },
  users: {
    list: () => api.get<{ lists: Person[] }>('/users').then((r) => r.data.lists ?? []),
  },
  campaigns: {
    list: (page = 1, limit = 50, params: Record<string, string | undefined> = {}) =>
      api.get<Page<Campaign>>('/campaigns', { params: { page, limit, ...params } }).then((r) => r.data),
    get: (id: string) => api.get<Campaign>(`/campaigns/${id}`).then((r) => r.data),
    create: (body: Record<string, unknown>) => api.post<Campaign>('/campaigns', body).then((r) => r.data),
    update: (id: string, body: Record<string, unknown>) => api.put<Campaign>(`/campaigns/${id}`, body).then((r) => r.data),
    remove: (id: string) => api.delete(`/campaigns/${id}`),
    buy: (id: string) => api.get<BuyCheck>(`/campaigns/${id}/buy`).then((r) => r.data),
    budget: (id: string) => api.get<BudgetSnapshot>(`/campaigns/${id}/budget`).then((r) => r.data),
    schedule: (id: string) => api.get<CampaignSchedule>(`/campaigns/${id}/schedule`).then((r) => r.data),
    saveSchedule: (id: string, hours: string) =>
      api.put<CampaignSchedule>(`/campaigns/${id}/schedule`, { hours }).then((r) => r.data),
    prices: (id: string) => api.get<CampaignPrice[] | null>(`/campaigns/${id}/prices`).then((r) => r.data ?? []),
    savePrices: (id: string, rows: CampaignPrice[]) =>
      api.put<CampaignPrice[] | null>(`/campaigns/${id}/prices`, { rows }).then((r) => r.data ?? []),
  },
  profile: {
    get: () => api.get<ProfileSettings>('/profile').then((r) => r.data),
    save: (timezone: string) => api.put<ProfileSettings>('/profile', { timezone }).then((r) => r.data),
  },
  links: {
    byAuction: (auctionId: string) =>
      api.get<CampaignAuction[] | null>('/campaign-auctions', { params: { auction_id: auctionId } }).then((r) => r.data ?? []),
    byCampaign: (campaignId: string) =>
      api.get<CampaignAuction[] | null>('/campaign-auctions', { params: { campaign_id: campaignId } }).then((r) => r.data ?? []),
    create: (auctionId: string, campaignId: string) =>
      api.post<CampaignAuction>('/campaign-auctions', { auction_id: auctionId, campaign_id: campaignId }).then((r) => r.data),
    remove: (auctionId: string, campaignId: string) => api.delete(`/campaign-auctions/${auctionId}/${campaignId}`),
  },
  limits: {
    list: (campaignId: string) =>
      api.get<CampaignLimit[] | null>('/campaign-limits', { params: { campaign_id: campaignId } }).then((r) => r.data ?? []),
    create: (body: { campaign_id: string; limit_type: string; limit_value: number }) =>
      api.post<CampaignLimit>('/campaign-limits', body).then((r) => r.data),
    update: (id: string, limitValue: number) =>
      api.put<CampaignLimit>(`/campaign-limits/${id}`, { limit_value: limitValue }).then((r) => r.data),
    remove: (id: string) => api.delete(`/campaign-limits/${id}`),
  },
  sources: {
    list: () => api.get<Source[] | null>('/sources').then((r) => r.data ?? []),
    create: (body: { source_id: string; name: string; status: string }) =>
      api.post<Source>('/sources', body).then((r) => r.data),
    update: (id: string, body: { source_id: string; name: string; status: string }) =>
      api.put<Source>(`/sources/${id}`, body).then((r) => r.data),
    remove: (id: string) => api.delete(`/sources/${id}`),
  },
  targetLists: {
    list: () => api.get<TargetLists>('/target-lists').then((r) => r.data),
  },
  targetDictionaries: {
    update: (dimension: string, id: number, body: { name?: string; status?: string }) =>
      api.put<TargetDictionaryRow>(`/target-dictionaries/${dimension}/${id}`, body).then((r) => r.data),
    remove: (dimension: string, id: number) => api.delete(`/target-dictionaries/${dimension}/${id}`),
  },
  lists: {
    list: (campaignId: string) =>
      api.get<CampaignList[] | null>('/campaign-lists', { params: { campaign_id: campaignId } }).then((r) => r.data ?? []),
    create: (body: { campaign_id: string; kind: string; type: string; value: string }) =>
      api.post<CampaignList>('/campaign-lists', body).then((r) => r.data),
    remove: (campaignId: string, kind: string, type: string, value: string) =>
      api.delete('/campaign-lists', { params: { campaign_id: campaignId, kind, type, value } }),
  },
  targets: {
    list: (campaignId: string) =>
      api.get<CampaignTarget[] | null>('/campaign-targets', { params: { campaign_id: campaignId } }).then((r) => r.data ?? []),
    create: (body: { campaign_id: string; dimension: string; target_flag: number; is_exclude: boolean }) =>
      api.post<CampaignTarget>('/campaign-targets', body).then((r) => r.data),
    remove: (campaignId: string, dimension: string, targetFlag: number) =>
      api.delete('/campaign-targets', { params: { campaign_id: campaignId, dimension, target_flag: targetFlag } }),
  },
  creatives: {
    list: (campaignId: string, page = 1, limit = 50) =>
      api.get<Page<Creative>>('/creatives', { params: { campaign_id: campaignId, page, limit } }).then((r) => r.data),
    get: (id: string) => api.get<Creative>(`/creatives/${id}`).then((r) => r.data),
    create: (body: Record<string, unknown>) => api.post<Creative>('/creatives', body).then((r) => r.data),
    update: (id: string, body: Record<string, unknown>) => api.put<Creative>(`/creatives/${id}`, body).then((r) => r.data),
    remove: (id: string) => api.delete(`/creatives/${id}`),
  },
  urlSettings: {
    get: (creativeId: string) =>
      api.get<URLSettings>(`/url-creative-settings/${creativeId}`, { silent: true }).then((r) => r.data),
    create: (body: { creative_id: string; redirect_url: string; tab_behavior: string }) =>
      api.post<URLSettings>('/url-creative-settings', body).then((r) => r.data),
    update: (creativeId: string, body: { creative_id: string; redirect_url: string; tab_behavior: string }) =>
      api.put<URLSettings>(`/url-creative-settings/${creativeId}`, body).then((r) => r.data),
    remove: (creativeId: string) => api.delete(`/url-creative-settings/${creativeId}`),
  },
  videoSettings: {
    get: (creativeId: string) =>
      api.get<VideoSettings>(`/video-creative-settings/${creativeId}`, { silent: true }).then((r) => r.data),
    create: (body: Record<string, unknown>) => api.post<VideoSettings>('/video-creative-settings', body).then((r) => r.data),
    update: (creativeId: string, body: Record<string, unknown>) =>
      api.put<VideoSettings>(`/video-creative-settings/${creativeId}`, body).then((r) => r.data),
    remove: (creativeId: string) => api.delete(`/video-creative-settings/${creativeId}`),
    inspect: (url: string) => api.post<VideoVastInspect>('/video-vast-inspect', { url }).then((r) => r.data),
  },
  displaySettings: {
    get: (creativeId: string) =>
      api.get<DisplaySettings>(`/display-creative-settings/${creativeId}`, { silent: true }).then((r) => r.data),
    create: (body: Record<string, unknown>) => api.post<DisplaySettings>('/display-creative-settings', body).then((r) => r.data),
    update: (creativeId: string, body: Record<string, unknown>) =>
      api.put<DisplaySettings>(`/display-creative-settings/${creativeId}`, body).then((r) => r.data),
    remove: (creativeId: string) => api.delete(`/display-creative-settings/${creativeId}`),
  },
  nativeSettings: {
    get: (creativeId: string) =>
      api.get<NativeSettings>(`/native-creative-settings/${creativeId}`, { silent: true }).then((r) => r.data),
    create: (body: { creative_id: string; native_version: string; link_url: string; clicktrackers: string[] }) =>
      api.post<NativeSettings>('/native-creative-settings', body).then((r) => r.data),
    update: (creativeId: string, body: { creative_id: string; native_version: string; link_url: string; clicktrackers: string[] }) =>
      api.put<NativeSettings>(`/native-creative-settings/${creativeId}`, body).then((r) => r.data),
    remove: (creativeId: string) => api.delete(`/native-creative-settings/${creativeId}`),
  },
  assetTypes: {
    list: (auctionId?: string) =>
      api
        .get<NativeAssetType[] | null>('/native-asset-types', { params: auctionId ? { auction_id: auctionId } : {} })
        .then((r) => r.data ?? []),
    create: (body: { auction_id: string; code: number; kind: string; name: string }) =>
      api.post<NativeAssetType>('/native-asset-types', body).then((r) => r.data),
    update: (id: string, name: string) => api.put<NativeAssetType>(`/native-asset-types/${id}`, { name }).then((r) => r.data),
    remove: (id: string) => api.delete(`/native-asset-types/${id}`),
  },
  assets: {
    list: (creativeId: string) =>
      api.get<NativeAsset[] | null>('/native-assets', { params: { creative_id: creativeId } }).then((r) => r.data ?? []),
    create: (body: Record<string, unknown>) => api.post<NativeAsset>('/native-assets', body).then((r) => r.data),
    update: (id: string, body: Record<string, unknown>) => api.put<NativeAsset>(`/native-assets/${id}`, body).then((r) => r.data),
    remove: (id: string) => api.delete(`/native-assets/${id}`),
  },
  trackers: {
    list: (creativeId: string) =>
      api
        .get<NativeEventtracker[] | null>('/native-eventtrackers', { params: { creative_id: creativeId } })
        .then((r) => r.data ?? []),
    create: (body: { creative_id: string; event: number; method: number; url: string }) =>
      api.post<NativeEventtracker>('/native-eventtrackers', body).then((r) => r.data),
    remove: (id: string) => api.delete(`/native-eventtrackers/${id}`),
  },
  stats: {
    list: (params: Record<string, string | number | undefined> = {}) =>
      api.get<StatsPage>('/stats', { params }).then((r) => r.data),
  },
  finance: {
    balance: () => api.get<FinanceBalance>('/finance/balance').then((r) => r.data),
    userBalance: (id: string) => api.get<FinanceBalance>(`/finance/users/${id}/balance`).then((r) => r.data),
    credit: (id: string, body: { amount: string; idempotency_key: string; comment?: string }) =>
      api.post<FinanceBalance>(`/finance/users/${id}/credit`, body).then((r) => r.data),
    debit: (id: string, body: { amount: string; idempotency_key: string; comment?: string }) =>
      api.post<FinanceBalance>(`/finance/users/${id}/debit`, body).then((r) => r.data),
  },
}

export async function findAuction(id: string): Promise<Auction | null> {
  try {
    return await demand.auctions.get(id)
  } catch {
    return null
  }
}

export async function findCampaign(id: string): Promise<Campaign | null> {
  const items = await allPages((page) => demand.campaigns.list(page, 200))
  return items.find((item) => item.id === id) ?? null
}

export async function findCreative(campaignId: string, id: string): Promise<Creative | null> {
  const items = await allPages((page) => demand.creatives.list(campaignId, page, 200))
  return items.find((item) => item.id === id) ?? null
}
