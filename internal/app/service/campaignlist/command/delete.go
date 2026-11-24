package command

import (
	"context"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// DeleteInput указывает одно значение списка.
type DeleteInput struct {
	CampaignID uuid.UUID
	Kind       string
	Type       string
	Value      string
}

// Delete удаляет одно значение списка.
func Delete(ctx context.Context, in DeleteInput) error {
	in.Value = strings.TrimSpace(in.Value)
	if in.CampaignID == uuid.Nil || in.Value == "" || !validKind(in.Kind) || !validType(in.Type) {
		return fmt.Errorf("%w: campaign list", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignList,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpDelete,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return err
	}
	return bus.Ack(res, domain.EntityCampaignList)
}
