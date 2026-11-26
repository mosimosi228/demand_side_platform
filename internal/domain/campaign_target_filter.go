package domain

// CampaignBit — бит кампании в индексе одного формата.
// Format — url, video, native или display.
type CampaignBit struct {
	BitID  uint32
	Format string
}

// CampaignTarget — одно включение или исключение кампании.
// TargetFlag — id справочника. У булева измерения это 0 (нет) или 1 (да).
// Dimension принадлежит формату кампании: видео-таргет не является таргетом баннера.
type CampaignTarget struct {
	BitID      uint32
	Dimension  string
	TargetFlag uint64
	IsExclude  bool
}

// BidRequestFacts — факты трафика, общие для всех форматов.
// Нулевой id значит, что факта не было. Id справочника начинается с 1.
// IsMobileNetwork, IsIPv6 и IsInApp известны всегда: false — настоящее значение, не «нет данных».
type BidRequestFacts struct {
	Country         uint64
	ISP             uint64
	Carrier         uint64
	IsMobileNetwork bool
	OS              uint64
	Client          uint64
	DeviceType      uint64
	DeviceModel     uint64
	DeviceLang      uint64
	IsIPv6          bool
	IsInApp         bool
	ClientVersion   uint64
	Site            uint64
}

// URLBidRequestFacts — факты url-показа.
type URLBidRequestFacts struct {
	BidRequestFacts
}

// VideoBidRequestFacts — факты видео-показа.
// Placement, Linear, Start delay, Pod и Skip относятся к креативу, не к таргетам кампании.
type VideoBidRequestFacts struct {
	BidRequestFacts
}

// NativeBidRequestFacts — факты нативного показа.
// Коды ассетов, пропорция картинки и версия native берутся из креатива, не из таргетов кампании.
type NativeBidRequestFacts struct {
	BidRequestFacts
	Context       uint64
	PlacementType uint64
}

// DisplayBidRequestFacts — факты баннерного показа.
// Тип баннера, MIME и размер берутся из креатива, не из таргетов кампании.
type DisplayBidRequestFacts struct {
	BidRequestFacts
}

// CampaignTargetFilter отбирает биты кампаний по их таргетам.
// У каждого формата свой набор таргетов.
type CampaignTargetFilter interface {
	Init(campaigns []CampaignBit, targets []CampaignTarget)
	MatchURL(facts URLBidRequestFacts) []uint32
	MatchVideo(facts VideoBidRequestFacts) []uint32
	MatchNative(facts NativeBidRequestFacts) []uint32
	MatchDisplay(facts DisplayBidRequestFacts) []uint32
}
