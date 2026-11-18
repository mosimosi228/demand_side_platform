package request

// CreateURLSettings is URL creative settings.
type CreateURLSettings struct {
	CreativeID  string `json:"creative_id" validate:"required,uuid4"`
	RedirectURL string `json:"redirect_url" validate:"required,url"`
	TabBehavior string `json:"tab_behavior" validate:"required,oneof=redirect_302 intermediate_page"`
}

// DeleteURLSettings is the creative id.
type DeleteURLSettings struct {
	CreativeID string `param:"creative_id" validate:"required,uuid4"`
}
