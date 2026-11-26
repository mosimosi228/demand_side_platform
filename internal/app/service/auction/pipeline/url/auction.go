package url

import (
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Candidate — одна кампания и её совпавшие URL-креативы.
type Candidate struct {
	Campaign  domain.Campaign
	Creatives []domain.URLCreative
}

// Auction — один url-аукцион, который идёт по своему пайплайну.
type Auction struct {
	BidRequest   *openrtb2.BidRequest
	Auction      domain.Auction
	Facts        domain.URLBidRequestFacts
	CampaignBits []uint32
	Campaigns    []domain.Campaign
	Candidates   []Candidate
	Source       domain.Source
	BidID        string
	BidResponse  *openrtb2.BidResponse
}
