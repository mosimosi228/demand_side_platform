package command

import (
	"context"
	"errors"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
)

// Update заменяет настройки video креатива.
func Update(ctx context.Context, in CreateInput) (*mapping.VideoCreativeSetting, error) {
	if err := prepare(ctx, &in); err != nil {
		return nil, err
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
