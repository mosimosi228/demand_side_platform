package request

import "encoding/json"

// CreateVideoSettings — настройки video-креатива.
type CreateVideoSettings struct {
	CreativeID  string          `json:"creative_id" validate:"required,uuid4"`
	VastURL     string          `json:"vast_url" validate:"required,url"`
	MimeTypes   []string        `json:"mime_types"`
	Duration    *int32          `json:"duration" validate:"omitempty,gt=0"`
	Width       *int32          `json:"width" validate:"omitempty,gt=0"`
	Height      *int32          `json:"height" validate:"omitempty,gt=0"`
	SkipAfter   int32           `json:"skip_after" validate:"gte=0"`
	RedirectURL *string         `json:"redirect_url" validate:"omitempty,url"`
	IsVPAID     bool            `json:"is_vpaid"`
	Pixels      json.RawMessage `json:"pixels"`
	Placement   int32           `json:"placement" validate:"gte=1,lte=5"`
	Linearity   int32           `json:"linearity" validate:"oneof=1 2"`
	StartDelay  int32           `json:"start_delay"`
	PodSeq      int32           `json:"pod_seq"`
}

// Validate проверяет документ пикселей.
func (r CreateVideoSettings) Validate() error {
	return jsonDoc(r.Pixels)
}

// InspectVideoVast — URL VAST link, который нужно скачать и разобрать.
type InspectVideoVast struct {
	URL string `json:"url" validate:"required,url"`
}

// DeleteVideoSettings — id креатива.
type DeleteVideoSettings struct {
	CreativeID string `param:"creative_id" validate:"required,uuid4"`
}
