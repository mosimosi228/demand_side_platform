package request

// CreateAuction is the JSON body for a new auction.
type CreateAuction struct {
	Title        string   `json:"title" validate:"max=255"`
	Format       string   `json:"format" validate:"required,oneof=url video native display"`
	Type         string   `json:"type" validate:"required,oneof=pmp oa pg"`
	Status       string   `json:"status" validate:"required,oneof=active inactive blocked deleted moderated"`
	FloorPrice   float64  `json:"floor_price" validate:"gte=0"`
	IsFixedPrice bool     `json:"is_fixed_price"`
	PaymentModel string   `json:"payment_model" validate:"required,oneof=per_show per_click"`
	RateWindow   int32    `json:"rate_window" validate:"required,gte=1"`
	RateLimit    int32    `json:"rate_limit" validate:"gte=0"`
	Categories   []string `json:"categories" validate:"dive,oneof=IAB24 IAB25-3 IAB19 IAB18 IAB17 IAB16 IAB15 IAB14 IAB13 IAB12 IAB9 IAB8 IAB7 IAB3 IAB2"`
}

// DeleteAuction is the path id of an auction.
type DeleteAuction struct {
	ID string `param:"id" validate:"required,uuid4"`
}
