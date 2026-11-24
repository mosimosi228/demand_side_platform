package command

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// DeleteInput указывает настройки native по креативу.
type DeleteInput struct {
	CreativeID uuid.UUID
}

// Delete удаляет настройки native.
func Delete(ctx context.Context, creativeID uuid.UUID) error {
	if creativeID == uuid.Nil {
		return fmt.Errorf("%w: creative_id is required", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpDelete,
			domain.MetaInput: DeleteInput{CreativeID: creativeID},
		},
	})
	if err != nil {
		return err
	}
	return bus.Ack(res, domain.EntityNativeCreativeSettings)
}
