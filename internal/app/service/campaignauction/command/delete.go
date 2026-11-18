package command

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// DeleteInput identifies a campaign-auction link.
type DeleteInput struct {
	AuctionID  uuid.UUID
	CampaignID uuid.UUID
}

// Delete removes the link.
func Delete(ctx context.Context, auctionID, campaignID uuid.UUID) error {
	if auctionID == uuid.Nil || campaignID == uuid.Nil {
		return fmt.Errorf("%w: auction_id and campaign_id are required", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignAuction,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpDelete,
			domain.MetaInput: DeleteInput{AuctionID: auctionID, CampaignID: campaignID},
		},
	})
	if err != nil {
		return err
	}
	return bus.Ack(res, domain.EntityCampaignAuction)
}
