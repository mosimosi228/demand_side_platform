package request

// CreateCampaign is the JSON body for a new campaign.
type CreateCampaign struct {
	Title                string   `json:"title" validate:"max=255"`
	Format               string   `json:"format" validate:"required,oneof=url video native display"`
	Status               string   `json:"status" validate:"required,oneof=active inactive blocked deleted moderated"`
	PaymentModel         string   `json:"payment_model" validate:"required,oneof=per_show per_click"`
	CreativeRotationType string   `json:"creative_rotation_type" validate:"required,oneof=random weight ctr_based"`
	CPM                  float64  `json:"cpm" validate:"gte=0"`
	Categories           []string `json:"categories" validate:"dive,oneof=IAB24 IAB25-3 IAB19 IAB18 IAB17 IAB16 IAB15 IAB14 IAB13 IAB12 IAB9 IAB8 IAB7 IAB3 IAB2"`
	OwnerID              string   `json:"owner_id" validate:"omitempty,uuid"`
}

// DeleteCampaign is the path id of a campaign.
type DeleteCampaign struct {
	ID string `param:"id" validate:"required,uuid4"`
}
