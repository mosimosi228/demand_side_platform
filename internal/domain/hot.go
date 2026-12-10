package domain

import "github.com/google/uuid"

// Format — формат аукциона и кампании.
type Format uint8

const (
	FormatURL Format = iota + 1
	FormatVideo
	FormatNative
	FormatDisplay
)

// Path — сегмент пути ask: url, video, native или display.
func (f Format) Path() string {
	switch f {
	case FormatURL:
		return "url"
	case FormatVideo:
		return "video"
	case FormatNative:
		return "native"
	case FormatDisplay:
		return "display"
	default:
		return ""
	}
}

// AuctionKind — pmp, открытый аукцион или programmatic guaranteed.
type AuctionKind uint8

const (
	AuctionPMP AuctionKind = iota + 1
	AuctionOA
	AuctionPG
)

// Status — состояние строки. Bid path пропускает всё, кроме active.
type Status uint8

const (
	StatusActive Status = iota + 1
	StatusInactive
	StatusBlocked
	StatusDeleted
	StatusModerated
)

// Payment — оплата за показ или за клик.
type Payment uint8

const (
	PaymentPerShow Payment = iota + 1
	PaymentPerClick
)

// Rotation — выбор креатива внутри кампании.
type Rotation uint8

const (
	RotationRandom Rotation = iota + 1
	RotationWeight
	RotationCTR
)

// TabBehavior — как открывается URL-креатив.
type TabBehavior uint8

const (
	TabRedirect302 TabBehavior = iota + 1
	TabIntermediatePage
)

// NativeKind — вид значения нативного ассета.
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

// Categories — битовая маска категорий IAB. Один бит на код каталога.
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

// LimitSet отмечает, какие лимиты кампании заданы. Ноль в поле — настоящий потолок.
type LimitSet uint8

const (
	LimitMoneyDay LimitSet = 1 << iota
	LimitShowDay
	LimitClickDay
	LimitMoneyAll
	LimitClickAll
	LimitShowAll
)

// Limits — шесть лимитов кампании в фиксированных полях.
type Limits struct {
	MoneyDay int64
	ShowDay  int64
	ClickDay int64
	MoneyAll int64
	ClickAll int64
	ShowAll  int64
	Set      LimitSet
}

// Auction — один аукцион для bid path.
// CampaignBits указывают на кампании, которые хранятся один раз по bit id.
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

// Campaign — тело одной кампании. BitID — индекс в битмапе.
type Campaign struct {
	BitID      uint32
	ID         uuid.UUID
	OwnerID    uuid.UUID
	Title      string
	Format     Format
	Status     Status
	Payment    Payment
	Rotation   Rotation
	CPM        float64
	Categories Categories
	Limits     Limits
	// Hours — недельная маска. HoursKnown ложь значит, что ограничения часа нет.
	Hours      Hours
	HoursKnown bool
	// Zone — пояс IANA владельца. Пустая строка берёт budget.day_timezone.
	Zone    string
	URL     []URLCreative
	Video   []VideoCreative
	Native  []NativeCreative
	Display []DisplayCreative
}

// Creative — общая часть креатива любого формата.
// End — unix-секунды. Ноль значит, что креатив не истекает.
// Adomain сверяется с badv после битмапа кампаний.
type Creative struct {
	ID        uuid.UUID
	Name      string
	Status    Status
	Weight    int32
	Start     int64
	End       int64
	TargetURL string
	Adomain   []string
	Positions []int32
	// CTR — сглаженный CTR фонового пересчёта. Ротация ctr_based берёт его как вес.
	CTR float64
}

// URLCreative — URL-креатив.
type URLCreative struct {
	Creative
	RedirectURL string
	Tab         TabBehavior
}

// VideoCreative — один VAST-креатив.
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

// DisplayCreative — баннер-картинка или баннер-iframe.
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

// NativeCreative сверяется с показом после битмапа кампаний.
type NativeCreative struct {
	Creative
	Version       string
	LinkURL       string
	ClickTrackers []string
	Trackers      []NativeTracker
	Assets        []NativeAsset
}

// NativeTracker — один трекер события.
type NativeTracker struct {
	Event  int32
	Method int32
	URL    string
}

// NativeAsset — одно значение ассета. Code — код IAB или код аукциона, не id строки.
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
