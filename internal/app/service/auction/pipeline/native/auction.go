package native

import (
	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Candidate holds one campaign and its matched native creatives.
type Candidate struct {
	Campaign  domain.Campaign
	Creatives []domain.NativeCreative
}

// Auction is one native auction running through its pipeline.
type Auction struct {
	BidRequest   *openrtb2.BidRequest
	NativeReq    *bid.NativeRequest
	Auction      domain.Auction
	Facts        domain.NativeBidRequestFacts
	CampaignBits []uint32
	Campaigns    []domain.Campaign
	Candidates   []Candidate
	Source       domain.Source
	BidResponse  *openrtb2.BidResponse
}
