package display

import (
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Candidate — одна кампания и её совпавшие display-креативы.
type Candidate struct {
	Campaign  domain.Campaign
	Creatives []domain.DisplayCreative
}

// Auction — один display-аукцион, который идёт по своему пайплайну.
type Auction struct {
	BidRequest   *openrtb2.BidRequest
	Auction      domain.Auction
	Facts        domain.DisplayBidRequestFacts
	CampaignBits []uint32
	Campaigns    []domain.Campaign
	Candidates   []Candidate
	Source       domain.Source
	BidID        string
	BidResponse  *openrtb2.BidResponse
}
