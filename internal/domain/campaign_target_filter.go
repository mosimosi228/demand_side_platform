package domain

// CampaignBit is a campaign bit placed into one format index.
// Format is url, video, native or display.
type CampaignBit struct {
	BitID  uint32
	Format string
}

// CampaignTarget is one include or exclude edge of a campaign.
// TargetFlag is a dictionary id. For a boolean dimension it is 0 (no) or 1 (yes).
// Dimension belongs to the campaign format: a video target is not a display target.
type CampaignTarget struct {
	BitID      uint32
	Dimension  string
	TargetFlag uint64
	IsExclude  bool
}

// BidRequestFacts are the traffic facts shared by every format.
// A zero id means that fact did not arrive. Dictionary ids start at 1.
// IsMobileNetwork and IsIPv6 are always known: false is a real value, not "missing".
type BidRequestFacts struct {
	Country         uint64
	Region          uint64
	ISP             uint64
	Carrier         uint64
	IsMobileNetwork bool
	OS              uint64
	Client          uint64
	DeviceType      uint64
	DeviceModel     uint64
	DeviceLang      uint64
	IsIPv6          bool
	ClientVersion   uint64
	Category        uint64
}

// URLBidRequestFacts are the facts of a url impression.
type URLBidRequestFacts struct {
	BidRequestFacts
}

// VideoBidRequestFacts are the facts of a video impression.
type VideoBidRequestFacts struct {
	BidRequestFacts
	Placement      uint64
	Linearity      uint64
	StartDelay     uint64
	PlaybackMethod uint64
	Protocols      uint64
	API            uint64
	Mimes          uint64
	PodSeq         uint64
	Skippable      bool
	Rewarded       bool
}

// NativeBidRequestFacts are the facts of a native impression.
type NativeBidRequestFacts struct {
	BidRequestFacts
	Context        uint64
	ContextSubtype uint64
	PlacementType  uint64
	Version        uint64
	Asset          uint64
	ImageAspect    uint64
}

// DisplayBidRequestFacts are the facts of a display impression.
type DisplayBidRequestFacts struct {
	BidRequestFacts
	BannerSize uint64
	BType      uint64
	API        uint64
	Mimes      uint64
	ExpDir     uint64
	VCM        bool
}

// CampaignTargetFilter selects campaign bits by their targets.
// Each format has its own target set.
type CampaignTargetFilter interface {
	Init(campaigns []CampaignBit, targets []CampaignTarget)
	MatchURL(facts URLBidRequestFacts) []uint32
	MatchVideo(facts VideoBidRequestFacts) []uint32
	MatchNative(facts NativeBidRequestFacts) []uint32
	MatchDisplay(facts DisplayBidRequestFacts) []uint32
}
