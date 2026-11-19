package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// Update replaces video settings for a creative.
func Update(ctx context.Context, in CreateInput) (*mapping.VideoCreativeSetting, error) {
	in.VastURL = strings.TrimSpace(in.VastURL)
	if in.CreativeID == uuid.Nil || in.VastURL == "" || in.SkipAfter < 0 {
		return nil, fmt.Errorf("%w: video settings", domain.ErrValidation)
	}
	if len(in.Pixels) > 0 && !json.Valid(in.Pixels) {
		return nil, fmt.Errorf("%w: pixels", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityVideoCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.VideoCreativeSetting)
	if !ok || row == nil {
		return nil, errors.New("video_creative_settings: empty result")
	}
	return row, nil
}
