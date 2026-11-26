package native

import (
	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Candidate — одна кампания и её совпавшие native-креативы.
type Candidate struct {
	Campaign  domain.Campaign
	Creatives []domain.NativeCreative
}

// Auction — один native-аукцион, который идёт по своему пайплайну.
type Auction struct {
	BidRequest   *openrtb2.BidRequest
	NativeReq    *bid.NativeRequest
	Auction      domain.Auction
	Facts        domain.NativeBidRequestFacts
	CampaignBits []uint32
	Campaigns    []domain.Campaign
	Candidates   []Candidate
	Source       domain.Source
	BidID        string
	BidResponse  *openrtb2.BidResponse
}
