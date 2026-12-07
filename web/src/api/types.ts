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
  is_private: boolean
  external_id?: string | null
  created_at: string
  updated_at: string
}

export interface AuctionUser {
  user_id: string
  email: string
  username: string
  created_at: string
}

export interface Person {
  id: string
  email: string
  username: string
}

export interface FinanceBalance {
  free: string
  leased: string
  balance: string
}

export interface FinanceLine {
  campaign_id: string
  amount: string
}

export interface FinanceTx {
  id: string
  kind: string
  amount: string
  comment: string
  created_at: string
  window_start?: string
  campaigns: FinanceLine[]
}

export interface CampaignSchedule {
  hours: string
  timezone: string
}

export interface ProfileSettings {
  timezone: string
  zones: string[]
}

export interface Campaign {
  id: string
  bit_id: number
  title: string | null
  format: Format
  status: Status
  payment_model: PaymentModel
  creative_rotation_type: Rotation
  cpm: number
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

export interface CampaignPrice {
  site_id: string
  spot_id: string
  price: number
}

export interface CampaignTarget {
  campaign_id: string
  dimension: string
  target_flag: number
  is_exclude: boolean
  created_at: string
}

export interface TargetListItem {
  id: number
  name: string
  country_id?: number | null
  os_id?: number | null
  browser_id?: number | null
}

export interface TargetLists {
  country: TargetListItem[]
  isp: TargetListItem[]
  carrier: TargetListItem[]
  os: TargetListItem[]
  client: TargetListItem[]
  device_model: TargetListItem[]
  device_lang: TargetListItem[]
  client_version: TargetListItem[]
  os_version?: TargetListItem[]
  site?: TargetListItem[]
}

export interface TargetDictionaryRow {
  id: number
  code?: string
  name?: string
  value?: string
  browser?: string
  os?: string
  version?: string
  status?: string
}

export interface BuyCheckItem {
  code: string
  ok: boolean
  detail: string
}

export interface BuyCheck {
  can_buy: boolean
  checks: BuyCheckItem[]
}

export interface Creative {
  id: string
  campaign_id: string
  name: string
  positions: number[] | null
  status: Status
  weight: number
  ctr: number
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
  placement: number
  linearity: number
  start_delay: number
  pod_seq: number
  redirect_url: string | null
  is_vpaid: boolean
  pixels: unknown
}

export interface VideoVastInspect {
  url: string
  mime_types: string[]
  duration: number | null
  width: number | null
  height: number | null
  is_vpaid: boolean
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
  created_at?: string
  updated_at?: string
}

export interface NativeEventtracker {
  id: string
  creative_id: string
  event: number
  method: number
  url: string
  created_at: string
}

export interface AuctionTestCampaignRef {
  bit_id: number
  campaign_id: string
  title: string
  cpm: number
  bid_cpm?: number
}

export interface AuctionTestChance extends AuctionTestCampaignRef {
  chance: number
}

export interface AuctionTestDroppedCampaign extends AuctionTestCampaignRef {
  step_code: string
  step_title: string
  reason: string
}

export interface AuctionTestStep {
  code: string
  title: string
  before_count: number
  after_count: number
  dropped_count: number
  target_in: boolean
  target_out: boolean
  target_dropped: boolean
  stopped_auction: boolean
  reason?: string
  dropped?: AuctionTestDroppedCampaign[]
  chances?: AuctionTestChance[]
}

export interface AuctionTestAppliedParam {
  key: string
  label: string
  value: string
  origin: string
}

export interface AuctionTestWinner {
  id: string
  title: string
  cpm: number
  bid_cpm?: number
  creative_id: string
  price: number
  bid_response: OpenRTBBidResponse | null
}

export interface BudgetCounter {
  kind: LimitType
  cap: number
  used: number
  left: number
  held: number
}

export interface BudgetSnapshot {
  campaign_id: string
  title?: string
  stopped: boolean
  counters: BudgetCounter[]
}

export interface AuctionTestResult {
  auction: {
    id: string
    title: string
    format: Format
    status: Status
    floor_price: number
    is_fixed_price: boolean
  }
  applied_params: AuctionTestAppliedParam[]
  winner: AuctionTestWinner | null
  passed_campaigns: AuctionTestCampaignRef[]
  chances: AuctionTestChance[]
  dropped_campaigns: AuctionTestDroppedCampaign[]
  steps: AuctionTestStep[]
  duration_ms: number
  budgets: BudgetSnapshot[]
  bid_request: Record<string, unknown>
}

export interface OpenRTBBid {
  id: string
  impid: string
  price: number
  adm?: string
  adomain?: string[]
  cid?: string
  crid?: string
  w?: number
  h?: number
  mtype?: number
  ext?: Record<string, unknown>
}

export interface OpenRTBSeatBid {
  seat?: string
  bid: OpenRTBBid[]
}

export interface OpenRTBBidResponse {
  id: string
  cur?: string
  seatbid?: OpenRTBSeatBid[]
}

export interface StatRow {
  group_key: string
  title?: string
  bids: number
  nurls: number
  impressions: number
  clicks: number
  spend_micros: number
}

export interface StatsPage {
  items: StatRow[]
  total?: number
}
