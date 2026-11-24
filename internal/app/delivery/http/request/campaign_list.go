package request

// CreateCampaignList is one whitelist or blacklist value.
type CreateCampaignList struct {
	CampaignID string `json:"campaign_id" validate:"required,uuid4"`
	Kind       string `json:"kind" validate:"required,oneof=whitelist blacklist"`
	Type       string `json:"type" validate:"required,oneof=ip site spot domain source bundle"`
	Value      string `json:"value" validate:"required,min=1,max=2048"`
}

// ListCampaignLists selects a campaign.
type ListCampaignLists struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
}

// DeleteCampaignList identifies one value.
type DeleteCampaignList struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
	Kind       string `query:"kind" validate:"required,oneof=whitelist blacklist"`
	Type       string `query:"type" validate:"required,oneof=ip site spot domain source bundle"`
	Value      string `query:"value" validate:"required,min=1,max=2048"`
}
