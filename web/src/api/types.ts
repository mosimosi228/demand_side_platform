export type Format = 'url' | 'video' | 'native' | 'display'
export type AuctionKind = 'pmp' | 'oa' | 'pg'
export type Status = 'active' | 'inactive' | 'blocked' | 'deleted' | 'moderated'
export type PaymentModel = 'per_show' | 'per_click'
export type Rotation = 'random' | 'weight' | 'ctr_based'
export type TabBehavior = 'redirect_302' | 'intermediate_page'
export type LimitType = 'money_day' | 'show_day' | 'click_day' | 'money_all' | 'click_all' | 'show_all'
export type AssetKind =
  | 'title'
  | 'text'
  | 'sponsored'
  | 'cta'
  | 'rating'
  | 'likes'
  | 'downloads'
  | 'price'
  | 'sale_price'
  | 'phone'
  | 'address'
  | 'display_url'
  | 'html'
  | 'icon'
  | 'image'
  | 'video'

export interface Page<T> {
  lists: T[] | null
  page: number
  limit: number
  total: number
}

export interface Auction {
  id: string
  title: string | null
  format: Format
  type: AuctionKind
  status: Status
  floor_price: number
  is_fixed_price: boolean
  payment_model: PaymentModel
  rate_window: number
  rate_limit: number
  categories: string[] | null
  created_at: string
  updated_at: string
}

export interface Person {
  id: string
  email: string
  username: string
}

export interface Campaign {
  id: string
  bit_id: number
  title: string | null
  format: Format
  status: Status
  payment_model: PaymentModel
  creative_rotation_type: Rotation
  categories: string[] | null
  owner_id: string | null
  created_at: string
  updated_at: string
}

export interface CampaignAuction {
  auction_id: string
  campaign_id: string
}

export interface CampaignLimit {
  id: string
  campaign_id: string
  limit_type: LimitType
  limit_value: number
  created_at: string
  updated_at: string
}

export interface CampaignList {
  campaign_id: string
  kind: 'whitelist' | 'blacklist'
  type: string
  value: string
}

export interface CampaignTarget {
  campaign_id: string
  dimension: string
  target_flag: number
  is_exclude: boolean
  created_at: string
}

export interface Creative {
  id: string
  campaign_id: string
  status: Status
  weight: number
  start_at: string
  end_at: string | null
  target_url: string
  adomain: string[] | null
  created_at: string
  updated_at: string
}

export interface URLSettings {
  creative_id: string
  redirect_url: string
  tab_behavior: TabBehavior
}

export interface VideoSettings {
  creative_id: string
  vast_url: string
  mime_types: string[] | null
  duration: number | null
  width: number | null
  height: number | null
  skip_after: number
  redirect_url: string | null
  is_vpaid: boolean
  pixels: unknown
}

export interface DisplaySettings {
  creative_id: string
  width: number
  height: number
  image_url: string | null
  mime_type: string | null
  alt_text: string | null
  iframe_url: string | null
  redirect_url: string | null
  pixels: unknown
}

export interface NativeSettings {
  creative_id: string
  native_version: string
  link_url: string
  clicktrackers: string[] | null
}

export interface NativeAssetType {
  id: string
  auction_id: string | null
  code: number
  kind: AssetKind
  name: string
  created_at: string
}

export interface NativeAsset {
  id: string
  creative_id: string
  asset_type_id: string
  kind: AssetKind
  position: number
  required: boolean
  text_value: string | null
  number_value: string | number | null
  image_url: string | null
  image_width: number | null
  image_height: number | null
  mime_type: string | null
  vast_url: string | null
  created_at: string
  updated_at: string
}

export interface Source {
  id: string
  source_id: string
  name: string
  status: Status
}

export interface NativeEventtracker {
  id: string
  creative_id: string
  event: number
  method: number
  url: string
  created_at: string
}
