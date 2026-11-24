package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auctionuser"
	"ad-network/demand/internal/app/service/campaign/command"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись кампаний.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityCampaign, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("campaign: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("campaign: bad input")
	}
	row, err := db.Q.CreateCampaign(ctx, mapping.CreateCampaignParams{
		Title:                in.Title,
		Format:               in.Format,
		Status:               in.Status,
		PaymentModel:         in.PaymentModel,
		CreativeRotationType: in.CreativeRotationType,
		Categories:           in.Categories,
		OwnerID:              &in.OwnerID,
		Cpm:                  in.CPM,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	if err := targetfilter.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaign, EntityID: row.ID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.UpdateInput)
	if !ok {
		return nil, errors.New("campaign: bad input")
	}
	before, err := db.Q.GetCampaign(ctx, in.ID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	var row *mapping.Campaign
	if in.Any {
		row, err = db.Q.UpdateCampaignAny(ctx, mapping.UpdateCampaignAnyParams{
			ID:                   in.ID,
			Title:                in.Title,
			Format:               in.Format,
			Status:               in.Status,
			PaymentModel:         in.PaymentModel,
			CreativeRotationType: in.CreativeRotationType,
			Categories:           in.Categories,
			OwnerID:              &in.OwnerID,
			Cpm:                  in.CPM,
		})
	} else {
		row, err = db.Q.UpdateCampaign(ctx, mapping.UpdateCampaignParams{
			ID:                   in.ID,
			Title:                in.Title,
			Format:               in.Format,
			Status:               in.Status,
			PaymentModel:         in.PaymentModel,
			CreativeRotationType: in.CreativeRotationType,
			Categories:           in.Categories,
			OwnerID:              &in.OwnerID,
			Cpm:                  in.CPM,
		})
	}
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	auctionIDs, err := db.Q.DeleteMismatchedCampaignAuctions(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	for _, auctionID := range auctionIDs {
		cache.InvalidateAuction(auctionID)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	if err := targetfilter.Reload(ctx); err != nil {
		return nil, err
	}
	if before.OwnerID == nil || *before.OwnerID != in.OwnerID {
		if err := auctionuser.GrantOnPrivateAuctions(ctx, row.ID, in.OwnerID); err != nil {
			return nil, err
		}
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaign, EntityID: row.ID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("campaign: bad input")
	}
	n, err := db.Q.DeleteCampaign(ctx, mapping.DeleteCampaignParams{ID: in.ID, OwnerID: in.OwnerID})
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	if err := targetfilter.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaign, EntityID: in.ID})
	return true, nil
}
