package request

// CreateNativeEventtracker is one tracker.
type CreateNativeEventtracker struct {
	CreativeID string `json:"creative_id" validate:"required,uuid4"`
	Event      int32  `json:"event" validate:"required,gte=1"`
	Method     int32  `json:"method" validate:"required,gte=1"`
	URL        string `json:"url" validate:"required,url"`
}

// ListNativeEventtrackers selects a creative.
type ListNativeEventtrackers struct {
	CreativeID string `query:"creative_id" validate:"required,uuid4"`
}

// DeleteNativeEventtracker is the path id.
type DeleteNativeEventtracker struct {
	ID string `param:"id" validate:"required,uuid4"`
}
