package request

// CreateNativeSettings is native creative settings.
type CreateNativeSettings struct {
	CreativeID    string   `json:"creative_id" validate:"required,uuid4"`
	NativeVersion string   `json:"native_version" validate:"required"`
	LinkURL       string   `json:"link_url" validate:"required,url"`
	Clicktrackers []string `json:"clicktrackers"`
}

// DeleteNativeSettings is the creative id.
type DeleteNativeSettings struct {
	CreativeID string `param:"creative_id" validate:"required,uuid4"`
}
