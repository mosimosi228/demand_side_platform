package stat

import (
	"time"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

// Kind — событие, которое DSP сам видел.
type Kind string

const (
	KindBid   Kind = "bid"
	KindNurl  Kind = "nurl"
	KindShow  Kind = "show"
	KindClick Kind = "click"
)

// Format — in-web или in-app, не формат креатива.
type Format uint8

const (
	FormatInWeb Format = iota + 1
	FormatInApp
)

// BidDto — подбор, который нода отдаёт соседу по uuid ставки.
type BidDto struct {
	BidID           string
	RequestID       string
	ImpID           string
	UserID          string
	CampaignID      uuid.UUID
	CreativeID      uuid.UUID
	AuctionID       uuid.UUID
	SourceID        uuid.UUID
	SiteID          string
	CountryID       uint64
	OSID            uint64
	DeviceModelID   uint64
	DeviceLangID    uint64
	ISPID           uint64
	CarrierID       uint64
	ClientID        uint64
	ClientVersionID uint64
	DeviceType      uint8
	IPv6            bool
	Mobile          bool
	Format          Format
	AuctionFormat   domain.Format
	Payment         domain.Payment
	SpendMicros     int64
	Day             time.Time
	EventAt         time.Time `json:"event_at,omitempty"`
	Advertise       string    `json:"advertise,omitempty"`
	Landing         string    `json:"landing,omitempty"`
}

// Event — строка stat_event. user_id только здесь.
type Event struct {
	BidDto
	Kind Kind
}

// DailyKey — ключ дневного rollup: без user_id и без Kind.
type DailyKey struct {
	Day             time.Time
	CampaignID      uuid.UUID
	CreativeID      uuid.UUID
	AuctionID       uuid.UUID
	SourceID        uuid.UUID
	SiteID          string
	CountryID       uint64
	OSID            uint64
	DeviceModelID   uint64
	DeviceLangID    uint64
	ISPID           uint64
	CarrierID       uint64
	ClientID        uint64
	ClientVersionID uint64
	DeviceType      uint8
	IPv6            bool
	Mobile          bool
	Format          Format
	AuctionFormat   domain.Format
	Payment         domain.Payment
}

// Row — одна строка отчёта.
type Row struct {
	GroupKey    string `json:"group_key"`
	Title       string `json:"title,omitempty"`
	Bids        uint64 `json:"bids"`
	Nurls       uint64 `json:"nurls"`
	Impressions uint64 `json:"impressions"`
	Clicks      uint64 `json:"clicks"`
	SpendMicros int64  `json:"spend_micros"`
}

// Query — фильтр GET /stats. GroupBy — срез, остальные поля сужают WHERE.
type Query struct {
	From             time.Time
	To               time.Time
	GroupBy          string
	Zone             string
	Since            time.Time
	CreativeIDs      []uuid.UUID
	AuctionIDs       []uuid.UUID
	SourceIDs        []uuid.UUID
	SiteIDs          []string
	CountryIDs       []uint64
	OSIDs            []uint64
	DeviceModelIDs   []uint64
	DeviceLangIDs    []uint64
	ISPIDs           []uint64
	CarrierIDs       []uint64
	ClientIDs        []uint64
	ClientVersionIDs []uint64
	DeviceTypes      []uint8
	IPv6             *bool
	Mobile           *bool
	Formats          []string
	AuctionFormats   []string
	Payments         []string
}

// Store держит снимок подбора в этом процессе.
type Store interface {
	Put(BidDto)
	Get(bidID string) (BidDto, bool)
	Drop(bidID string)
}

// Peer достаёт снимок у другой ноды.
type Peer interface {
	Fetch(bidID string) (BidDto, bool)
}

// Sink принимает батч событий этой ноды.
type Sink interface {
	Insert([]Event)
}

// Buffer копит события в памяти этой ноды.
type Buffer interface {
	Add(Event)
	Flush()
}

// Reader читает дневной rollup.
type Reader interface {
	Aggregate(q Query, campaignIDs []uuid.UUID) []Row
}
