package request

import (
	"encoding/json"
	"fmt"
)

// CreateDisplaySettings — настройки display-креатива.
type CreateDisplaySettings struct {
	CreativeID  string          `json:"creative_id" validate:"required,uuid4"`
	Width       int32           `json:"width" validate:"required,gte=1"`
	Height      int32           `json:"height" validate:"required,gte=1"`
	ImageURL    *string         `json:"image_url"`
	MimeType    *string         `json:"mime_type"`
	AltText     *string         `json:"alt_text"`
	IframeURL   *string         `json:"iframe_url"`
	RedirectURL *string         `json:"redirect_url"`
	Pixels      json.RawMessage `json:"pixels"`
}

// Validate требует один источник баннера и JSON-документ пикселей.
func (r CreateDisplaySettings) Validate() error {
	image := filled(r.ImageURL)
	iframe := filled(r.IframeURL)
	if image == iframe {
		return fmt.Errorf("image_url: set image_url or iframe_url")
	}
	if image && (!filled(r.MimeType) || !filled(r.RedirectURL)) {
		return fmt.Errorf("image_url: mime_type and redirect_url are required")
	}
	return jsonDoc(r.Pixels)
}

// DeleteDisplaySettings — id креатива.
type DeleteDisplaySettings struct {
	CreativeID string `param:"creative_id" validate:"required,uuid4"`
}
