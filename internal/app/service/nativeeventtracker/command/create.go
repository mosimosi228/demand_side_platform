package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — один трекер события.
type CreateInput struct {
	CreativeID uuid.UUID
	Event      int32
	Method     int32
	URL        string
}

// Create сохраняет трекер события и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.NativeCreativeEventtracker, error) {
	in.URL = strings.TrimSpace(in.URL)
	if in.CreativeID == uuid.Nil || in.Event < 1 || in.Method < 1 || in.URL == "" || !bid.TemplateURL(in.URL) {
		return nil, fmt.Errorf("%w: eventtracker", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeCreativeEventtracker,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.NativeCreativeEventtracker)
	if !ok || row == nil {
		return nil, errors.New("native_creative_eventtracker: empty result")
	}
	return row, nil
}
