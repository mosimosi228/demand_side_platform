package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — настройки display-креатива.
type CreateInput struct {
	CreativeID  uuid.UUID
	Width       int32
	Height      int32
	ImageURL    *string
	MimeType    *string
	AltText     *string
	IframeURL   *string
	RedirectURL *string
	Pixels      json.RawMessage
}

// Create сохраняет настройки display и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.DisplayCreativeSetting, error) {
	if in.CreativeID == uuid.Nil || in.Width < 1 || in.Height < 1 {
		return nil, fmt.Errorf("%w: display settings", domain.ErrValidation)
	}
	hasImage := in.ImageURL != nil && *in.ImageURL != ""
	hasIframe := in.IframeURL != nil && *in.IframeURL != ""
	if hasImage == hasIframe {
		return nil, fmt.Errorf("%w: image or iframe", domain.ErrValidation)
	}
	if hasImage && (in.MimeType == nil || *in.MimeType == "" || in.RedirectURL == nil || *in.RedirectURL == "") {
		return nil, fmt.Errorf("%w: image mime and redirect", domain.ErrValidation)
	}
	if len(in.Pixels) > 0 && !json.Valid(in.Pixels) {
		return nil, fmt.Errorf("%w: pixels", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityDisplayCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.DisplayCreativeSetting)
	if !ok || row == nil {
		return nil, errors.New("display_creative_settings: empty result")
	}
	return row, nil
}
