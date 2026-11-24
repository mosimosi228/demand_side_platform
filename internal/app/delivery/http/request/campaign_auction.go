package request

import "fmt"

// CreateCampaignAuction связывает кампанию с аукционом.
type CreateCampaignAuction struct {
	AuctionID  string `json:"auction_id" validate:"required,uuid4"`
	CampaignID string `json:"campaign_id" validate:"required,uuid4"`
}

// ListCampaignAuctions фильтрует связи по одному родителю.
type ListCampaignAuctions struct {
	AuctionID  string `query:"auction_id" validate:"omitempty,uuid4"`
	CampaignID string `query:"campaign_id" validate:"omitempty,uuid4"`
}

// Validate требует одного родителя для списка связей.
func (r ListCampaignAuctions) Validate() error {
	if r.AuctionID == "" && r.CampaignID == "" {
		return fmt.Errorf("auction_id or campaign_id is required")
	}
	return nil
}

// DeleteCampaignAuction указывает связь.
type DeleteCampaignAuction struct {
	AuctionID  string `param:"auction_id" validate:"required,uuid4"`
	CampaignID string `param:"campaign_id" validate:"required,uuid4"`
}
