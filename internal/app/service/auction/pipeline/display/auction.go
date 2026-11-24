package display

import (
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Candidate holds one campaign and its matched display creatives.
type Candidate struct {
	Campaign  domain.Campaign
	Creatives []domain.DisplayCreative
}

// Auction is one display auction running through its pipeline.
type Auction struct {
	BidRequest   *openrtb2.BidRequest
	Auction      domain.Auction
	Facts        domain.DisplayBidRequestFacts
	CampaignBits []uint32
	Campaigns    []domain.Campaign
	Candidates   []Candidate
	Source       domain.Source
	BidResponse  *openrtb2.BidResponse
}
