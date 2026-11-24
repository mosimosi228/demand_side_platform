package auctiontest

import (
	"ad-network/demand/internal/app/service/auction/trace"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

const (
	originSpecified = "указан"
	originRandom    = "случайный из списка"
	originEmpty     = "пусто"
	originFloor     = "floor аукциона"
)

// Params are structured auction-test inputs. Omitted fields are filled from dictionaries.
type Params struct {
	SourceID         *string  `json:"source_id"`
	Categories       []string `json:"categories"`
	BCat             []string `json:"bcat"`
	BAdv             []string `json:"badv"`
	BidFloor         *float64 `json:"bidfloor"`
	IP               string   `json:"ip"`
	SiteID           string   `json:"site_id"`
	SpotID           string   `json:"spot_id"`
	Domain           string   `json:"domain"`
	CountryID        *int64   `json:"country_id"`
	ISPID            *int64   `json:"isp_id"`
	CarrierID        *int64   `json:"carrier_id"`
	OSID             *int64   `json:"os_id"`
	ClientID         *int64   `json:"client_id"`
	ClientVersionID  *int64   `json:"client_version_id"`
	DeviceModelID    *int64   `json:"device_model_id"`
	DeviceLangID     *int64   `json:"device_lang_id"`
	DeviceType       *int32   `json:"device_type"`
	IsMobileNetwork  *bool    `json:"is_mobile_network"`
	IsIPv6           *bool    `json:"is_ipv6"`
	IsInApp          *bool    `json:"is_in_app"`
	Bundle           string   `json:"bundle"`
	BannerW          *int64   `json:"banner_w"`
	BannerH          *int64   `json:"banner_h"`
	BannerMIME       string   `json:"banner_mime"`
	BannerNoIframe   *bool    `json:"banner_no_iframe"`
	VideoMIMEs       []string `json:"video_mimes"`
	VideoMinDuration *int64   `json:"video_minduration"`
	VideoMaxDuration *int64   `json:"video_maxduration"`
	VideoPlacement   *int32   `json:"video_placement"`
	VideoLinearity   *int32   `json:"video_linearity"`
	VideoStartDelay  *int32   `json:"video_startdelay"`
	VideoSkip        *int8    `json:"video_skip"`
	NativeContext    *int32   `json:"native_context"`
	NativePlcmtType  *int32   `json:"native_plcmttype"`
}

// AppliedParam is a human-readable value actually used in the built request.
type AppliedParam struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Value  string `json:"value"`
	Origin string `json:"origin"`
}

// AuctionInfo is the auction snapshot in a test result.
type AuctionInfo struct {
	ID           uuid.UUID `json:"id"`
	Title        string    `json:"title"`
	Format       string    `json:"format"`
	Status       string    `json:"status"`
	FloorPrice   float64   `json:"floor_price"`
	IsFixedPrice bool      `json:"is_fixed_price"`
}

// Winner is the campaign that won the traced auction.
type Winner struct {
	ID          uuid.UUID             `json:"id"`
	Title       string                `json:"title"`
	CPM         float64               `json:"cpm"`
	CreativeID  uuid.UUID             `json:"creative_id"`
	Price       float64               `json:"price"`
	BidResponse *openrtb2.BidResponse `json:"bid_response"`
}

// Result is the traced multi-campaign auction test outcome.
type Result struct {
	Auction          AuctionInfo             `json:"auction"`
	AppliedParams    []AppliedParam          `json:"applied_params"`
	Winner           *Winner                 `json:"winner"`
	PassedCampaigns  []trace.CampaignRef     `json:"passed_campaigns"`
	Chances          []trace.Chance          `json:"chances"`
	DroppedCampaigns []trace.DroppedCampaign `json:"dropped_campaigns"`
	Steps            []trace.Step            `json:"steps"`
	DurationMs       float64                 `json:"duration_ms"`
}
