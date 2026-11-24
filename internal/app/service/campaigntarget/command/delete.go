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

// DeleteInput указывает одно ребро таргета.
type DeleteInput struct {
	CampaignID uuid.UUID
	Dimension  string
	TargetFlag int64
}

// Delete удаляет ребро таргета.
func Delete(ctx context.Context, campaignID uuid.UUID, dimension string, targetFlag int64) error {
	dimension = strings.TrimSpace(dimension)
	if campaignID == uuid.Nil || dimension == "" || targetFlag < 0 {
		return fmt.Errorf("%w: campaign target", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignTarget,
		Meta: map[string]any{
			domain.MetaOp: domain.OpDelete,
			domain.MetaInput: DeleteInput{
				CampaignID: campaignID,
				Dimension:  dimension,
				TargetFlag: targetFlag,
			},
		},
	})
	if err != nil {
		return err
	}
	return bus.Ack(res, domain.EntityCampaignTarget)
}
