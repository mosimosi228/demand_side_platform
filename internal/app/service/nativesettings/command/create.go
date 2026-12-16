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

// CreateInput — настройки native-креатива.
type CreateInput struct {
	CreativeID    uuid.UUID
	NativeVersion string
	LinkURL       string
	Clicktrackers []string
}

// Create сохраняет настройки native и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.NativeCreativeSetting, error) {
	in.NativeVersion = strings.TrimSpace(in.NativeVersion)
	in.LinkURL = strings.TrimSpace(in.LinkURL)
	if in.CreativeID == uuid.Nil || in.NativeVersion == "" || in.LinkURL == "" || !bid.TemplateURL(in.LinkURL) {
		return nil, fmt.Errorf("%w: native settings", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.NativeCreativeSetting)
	if !ok || row == nil {
		return nil, errors.New("native_creative_settings: empty result")
	}
	return row, nil
}
