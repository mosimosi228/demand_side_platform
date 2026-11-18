package video

import (
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Auction is one video auction running through its pipeline.
type Auction struct {
	BidRequest   *openrtb2.BidRequest
	Auction      domain.Auction
	Facts        domain.VideoBidRequestFacts
	CampaignBits []uint32
	SourceID     uuid.UUID
	BidResponse  *openrtb2.BidResponse
}
