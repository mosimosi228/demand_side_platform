package request

// CreateCampaignLimit is a new limit.
type CreateCampaignLimit struct {
	CampaignID string `json:"campaign_id" validate:"required,uuid4"`
	LimitType  string `json:"limit_type" validate:"required,oneof=money_day show_day click_day money_all click_all show_all"`
	LimitValue int64  `json:"limit_value" validate:"gte=0"`
}

// ListCampaignLimits selects a campaign.
type ListCampaignLimits struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
}

// UpdateCampaignLimit changes the stored value.
type UpdateCampaignLimit struct {
	LimitValue int64 `json:"limit_value" validate:"gte=0"`
}

// DeleteCampaignLimit is the path id.
type DeleteCampaignLimit struct {
	ID string `param:"id" validate:"required,uuid4"`
}
