package request

import "fmt"

// CreateCampaignAuction links a campaign to an auction.
type CreateCampaignAuction struct {
	AuctionID  string `json:"auction_id" validate:"required,uuid4"`
	CampaignID string `json:"campaign_id" validate:"required,uuid4"`
}

// ListCampaignAuctions filters links by one parent.
type ListCampaignAuctions struct {
	AuctionID  string `query:"auction_id" validate:"omitempty,uuid4"`
	CampaignID string `query:"campaign_id" validate:"omitempty,uuid4"`
}

// Validate requires one parent for the link list.
func (r ListCampaignAuctions) Validate() error {
	if r.AuctionID == "" && r.CampaignID == "" {
		return fmt.Errorf("auction_id or campaign_id is required")
	}
	return nil
}

// DeleteCampaignAuction identifies a link.
type DeleteCampaignAuction struct {
	AuctionID  string `param:"auction_id" validate:"required,uuid4"`
	CampaignID string `param:"campaign_id" validate:"required,uuid4"`
}
