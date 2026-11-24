package request

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

// CreateNativeAsset — один ассет на креативе.
type CreateNativeAsset struct {
	CreativeID  string  `json:"creative_id" validate:"required,uuid4"`
	AssetTypeID string  `json:"asset_type_id" validate:"required,uuid4"`
	Kind        string  `json:"kind" validate:"required,oneof=title text sponsored cta rating likes downloads price sale_price phone address display_url html icon image video"`
	Position    int32   `json:"position" validate:"gte=0"`
	Required    bool    `json:"required"`
	TextValue   *string `json:"text_value"`
	NumberValue *string `json:"number_value"`
	ImageURL    *string `json:"image_url"`
	ImageWidth  *int32  `json:"image_width"`
	ImageHeight *int32  `json:"image_height"`
	MimeType    *string `json:"mime_type"`
	VastURL     *string `json:"vast_url"`
}

// Validate проверяет, что полезная нагрузка соответствует kind ассета.
func (r CreateNativeAsset) Validate() error {
	text := filled(r.TextValue)
	number := filled(r.NumberValue)
	image := filled(r.ImageURL)
	vast := filled(r.VastURL)
	switch r.Kind {
	case "title", "text", "sponsored", "cta", "price", "sale_price", "phone", "address", "display_url", "html":
		if !text || number || image || vast {
			return fmt.Errorf("kind %s requires text_value only", r.Kind)
		}
	case "rating", "likes", "downloads":
		if !number || text || image || vast {
			return fmt.Errorf("kind %s requires number_value only", r.Kind)
		}
		var n pgtype.Numeric
		if err := n.Scan(*r.NumberValue); err != nil {
			return fmt.Errorf("number_value: invalid number")
		}
	case "icon", "image":
		if !image || text || number || vast || r.ImageWidth == nil || *r.ImageWidth < 1 || r.ImageHeight == nil || *r.ImageHeight < 1 {
			return fmt.Errorf("kind %s requires image_url, image_width and image_height", r.Kind)
		}
	case "video":
		if !vast || text || number || image {
			return fmt.Errorf("kind video requires vast_url only")
		}
	}
	return nil
}

// ListNativeAssets выбирает креатив.
type ListNativeAssets struct {
	CreativeID string `query:"creative_id" validate:"required,uuid4"`
}

// DeleteNativeAsset — id в пути.
type DeleteNativeAsset struct {
	ID string `param:"id" validate:"required,uuid4"`
}
