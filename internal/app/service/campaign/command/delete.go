package command

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// DeleteInput identifies a campaign.
type DeleteInput struct {
	ID      uuid.UUID
	OwnerID *uuid.UUID
}

// Delete removes a campaign. A nil owner removes any campaign.
func Delete(ctx context.Context, id uuid.UUID, ownerID *uuid.UUID) error {
	if id == uuid.Nil || (ownerID != nil && *ownerID == uuid.Nil) {
		return fmt.Errorf("%w: id is required", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaign,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpDelete,
			domain.MetaInput: DeleteInput{ID: id, OwnerID: ownerID},
		},
	})
	if err != nil {
		return err
	}
	return bus.Ack(res, domain.EntityCampaign)
}
