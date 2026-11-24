package request

// CreateCampaignTarget — одно ребро таргета.
type CreateCampaignTarget struct {
	CampaignID string `json:"campaign_id" validate:"required,uuid4"`
	Dimension  string `json:"dimension" validate:"required,min=1,max=64"`
	TargetFlag int64  `json:"target_flag" validate:"gte=0"`
	IsExclude  bool   `json:"is_exclude"`
}

// ListCampaignTargets выбирает кампанию.
type ListCampaignTargets struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
}

// DeleteCampaignTarget указывает одно ребро.
type DeleteCampaignTarget struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
	Dimension  string `query:"dimension" validate:"required,min=1,max=64"`
	TargetFlag int64  `query:"target_flag" validate:"gte=0"`
}
