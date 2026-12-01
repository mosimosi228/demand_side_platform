package request

// CreateCampaignList — одно значение вайтлиста или блеклиста.
type CreateCampaignList struct {
	CampaignID string `json:"campaign_id" validate:"required,uuid4"`
	Kind       string `json:"kind" validate:"required,oneof=whitelist blacklist"`
	Type       string `json:"type" validate:"required,oneof=ip site spot domain source bundle keyword"`
	Value      string `json:"value" validate:"required,min=1,max=2048"`
}

// ListCampaignLists выбирает кампанию.
type ListCampaignLists struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
}

// DeleteCampaignList указывает одно значение.
type DeleteCampaignList struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
	Kind       string `query:"kind" validate:"required,oneof=whitelist blacklist"`
	Type       string `query:"type" validate:"required,oneof=ip site spot domain source bundle keyword"`
	Value      string `query:"value" validate:"required,min=1,max=2048"`
}
