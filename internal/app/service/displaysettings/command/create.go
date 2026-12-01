package command

import (
	"context"
	"encoding/json"
	"errors"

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
	XHTML       string
	Pixels      json.RawMessage
}

// Create сохраняет настройки display и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.DisplayCreativeSetting, error) {
	in, err := prepare(ctx, in)
	if err != nil {
		return nil, err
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
