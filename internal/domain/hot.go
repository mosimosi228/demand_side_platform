package domain

import "github.com/google/uuid"

// Format is the auction and campaign format.
type Format uint8

const (
	FormatURL Format = iota + 1
	FormatVideo
	FormatNative
	FormatDisplay
)

// AuctionKind is pmp, open auction, or programmatic guaranteed.
type AuctionKind uint8

const (
	AuctionPMP AuctionKind = iota + 1
	AuctionOA
	AuctionPG
)

// Status is the stored row state. The bid path skips anything except active.
type Status uint8

const (
	StatusActive Status = iota + 1
	StatusInactive
	StatusBlocked
	StatusDeleted
	StatusModerated
)

// Payment is charged per show or per click.
type Payment uint8

const (
	PaymentPerShow Payment = iota + 1
	PaymentPerClick
)

// Rotation picks a creative inside a campaign.
type Rotation uint8

const (
	RotationRandom Rotation = iota + 1
	RotationWeight
	RotationCTR
)

// TabBehavior opens a URL creative.
type TabBehavior uint8

const (
	TabRedirect302 TabBehavior = iota + 1
	TabIntermediatePage
)

// NativeKind is the shape of a native asset value.
type NativeKind uint8

const (
	NativeTitle NativeKind = iota + 1
	NativeText
	NativeSponsored
	NativeCTA
	NativeRating
	NativeLikes
	NativeDownloads
	NativePrice
	NativeSalePrice
	NativePhone
	NativeAddress
	NativeDisplayURL
	NativeHTML
	NativeIcon
	NativeImage
	NativeVideo
)

// Categories is a bitmask of IAB categories. One bit per catalog code.
type Categories uint32

const (
	CategoryIAB24 Categories = 1 << iota
	CategoryIAB25_3
	CategoryIAB19
	CategoryIAB18
	CategoryIAB17
	CategoryIAB16
	CategoryIAB15
	CategoryIAB14
	CategoryIAB13
	CategoryIAB12
	CategoryIAB9
	CategoryIAB8
	CategoryIAB7
	CategoryIAB3
	CategoryIAB2
)

// LimitSet marks which campaign limits are present. A zero value is a real cap.
type LimitSet uint8

const (
	LimitMoneyDay LimitSet = 1 << iota
	LimitShowDay
	LimitClickDay
	LimitMoneyAll
	LimitClickAll
	LimitShowAll
)

// Limits holds the six campaign caps in fixed fields.
type Limits struct {
	MoneyDay int64
	ShowDay  int64
	ClickDay int64
	MoneyAll int64
	ClickAll int64
	ShowAll  int64
	Set      LimitSet
}

// Auction is one auction kept for the bid path.
// CampaignBits point at campaigns stored once by bit id.
type Auction struct {
	ID           uuid.UUID
	Format       Format
	Kind         AuctionKind
	Status       Status
	Floor        float64
	FixedPrice   bool
	Payment      Payment
	RateWindow   int32
	RateLimit    int32
	Categories   Categories
	CampaignBits []uint32
}

// Campaign is one campaign body. BitID is the bitmap index.
type Campaign struct {
	BitID      uint32
	ID         uuid.UUID
	Title      string
	Format     Format
	Status     Status
	Payment    Payment
	Rotation   Rotation
	CPM        float64
	Categories Categories
	Limits     Limits
	URL        []URLCreative
	Video      []VideoCreative
	Native     []NativeCreative
	Display    []DisplayCreative
}

// Creative is the part shared by every format.
// End is unix seconds. Zero means the creative does not expire.
// Adomain is checked against badv after the campaign bitmap.
type Creative struct {
	ID        uuid.UUID
	Status    Status
	Weight    int32
	Start     int64
	End       int64
	TargetURL string
	Adomain   []string
}

// URLCreative is a URL creative.
type URLCreative struct {
	Creative
	RedirectURL string
	Tab         TabBehavior
}

// VideoCreative is one VAST creative.
type VideoCreative struct {
	Creative
	VastURL     string
	Mimes       []string
	Duration    int32
	Width       int32
	Height      int32
	SkipAfter   int32
	Placement   int32
	Linearity   int32
	StartDelay  int32
	PodSeq      int32
	RedirectURL string
	VPAID       bool
	Pixels      []byte
}

// DisplayCreative is an image banner or an iframe banner.
type DisplayCreative struct {
	Creative
	Width       int32
	Height      int32
	ImageURL    string
	Mime        string
	Alt         string
	IframeURL   string
	RedirectURL string
	Pixels      []byte
}

// NativeCreative is matched against the impression after the campaign bitmap.
type NativeCreative struct {
	Creative
	Version       string
	LinkURL       string
	ClickTrackers []string
	Trackers      []NativeTracker
	Assets        []NativeAsset
}

// NativeTracker is one event tracker.
type NativeTracker struct {
	Event  int32
	Method int32
	URL    string
}

// NativeAsset is one asset value. Code is the IAB or auction asset code, not a row id.
type NativeAsset struct {
	Code     int32
	Kind     NativeKind
	Position int32
	Required bool
	Text     string
	Number   string
	ImageURL string
	Width    int32
	Height   int32
	Mime     string
	VastURL  string
}
