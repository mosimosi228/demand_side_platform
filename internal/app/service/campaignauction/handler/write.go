package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auctionuser"
	"ad-network/demand/internal/app/service/campaignauction/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись связей кампании с аукционом.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityCampaignAuction, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("campaign_auction: unknown op")
		}
	})
	b.RegisterFanout(domain.EntityCampaignAuction, func(msg eventbus.Message) {
		id, _ := msg.EntityID.(uuid.UUID)
		cache.InvalidateAuction(id)
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("campaign_auction: bad input")
	}
	auction, err := db.Q.GetAuction(ctx, in.AuctionID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	campaign, err := db.Q.GetCampaign(ctx, in.CampaignID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	if auction.Format != campaign.Format || auction.PaymentModel != campaign.PaymentModel {
		return nil, fmt.Errorf("%w: формат и модель оплаты должны совпадать", domain.ErrValidation)
	}
	if err := coverAuctionFloor(ctx, campaign, auction.FloorPrice); err != nil {
		return nil, err
	}
	if auction.IsPrivate {
		if campaign.OwnerID == nil {
			return nil, fmt.Errorf("%w: нет доступа к аукциону", domain.ErrValidation)
		}
		linked, err := auctionuser.Linked(ctx, in.AuctionID, *campaign.OwnerID)
		if err != nil {
			return nil, err
		}
		if !linked {
			return nil, fmt.Errorf("%w: нет доступа к аукциону", domain.ErrValidation)
		}
	}
	row, err := db.Q.CreateCampaignAuction(ctx, mapping.CreateCampaignAuctionParams{
		AuctionID:  in.AuctionID,
		CampaignID: in.CampaignID,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaignAuction, EntityID: in.AuctionID})
	return row, nil
}

func coverAuctionFloor(ctx context.Context, campaign *mapping.Campaign, floor float64) error {
	if campaign == nil {
		return fmt.Errorf("%w: кампания не найдена", domain.ErrValidation)
	}
	if err := domain.RejectCampaignBid(campaign.Cpm, floor); err != nil {
		return err
	}
	prices, err := db.Q.ListCampaignPricesByCampaign(ctx, campaign.ID)
	if err != nil {
		return err
	}
	for _, row := range prices {
		if row == nil {
			continue
		}
		if err := domain.RejectCampaignBid(row.Price, floor); err != nil {
			return err
		}
	}
	return nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("campaign_auction: bad input")
	}
	n, err := db.Q.DeleteCampaignAuction(ctx, mapping.DeleteCampaignAuctionParams{
		AuctionID:  in.AuctionID,
		CampaignID: in.CampaignID,
	})
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaignAuction, EntityID: in.AuctionID})
	return true, nil
}
