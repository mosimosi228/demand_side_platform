package command

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// DeleteInput identifies a custom asset type.
type DeleteInput struct {
	ID uuid.UUID
}

// Delete removes a custom asset type. Default IAB rows stay.
func Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("%w: id is required", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeAssetType,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpDelete,
			domain.MetaInput: DeleteInput{ID: id},
		},
	})
	if err != nil {
		return err
	}
	return bus.Ack(res, domain.EntityNativeAssetType)
}
