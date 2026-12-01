package command

import (
	"context"
	"errors"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
)

// Update заменяет настройки display креатива.
func Update(ctx context.Context, in CreateInput) (*mapping.DisplayCreativeSetting, error) {
	in, err := prepare(ctx, in)
	if err != nil {
		return nil, err
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityDisplayCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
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
