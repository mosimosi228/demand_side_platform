package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/internal/app/service/campaignlist/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись списков кампании и пересобирает набор в памяти.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityCampaignList, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, msg)
		case domain.OpDelete:
			return remove(ctx, msg)
		default:
			return nil, fmt.Errorf("campaign_list: unknown op")
		}
	})
}

func create(ctx context.Context, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("campaign_list: bad input")
	}
	row, err := db.Q.CreateCampaignList(ctx, mapping.CreateCampaignListParams{
		CampaignID: in.CampaignID,
		Kind:       mapping.CampaignListKind(in.Kind),
		Type:       mapping.CampaignListType(in.Type),
		Value:      in.Value,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err = campaignlist.Reload(ctx); err != nil {
		return nil, err
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntityCampaignList, EntityID: in.CampaignID})
	return row, nil
}

func remove(ctx context.Context, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("campaign_list: bad input")
	}
	n, err := db.Q.DeleteCampaignList(ctx, mapping.DeleteCampaignListParams{
		CampaignID: in.CampaignID,
		Kind:       mapping.CampaignListKind(in.Kind),
		Type:       mapping.CampaignListType(in.Type),
		Value:      in.Value,
	})
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err = campaignlist.Reload(ctx); err != nil {
		return nil, err
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntityCampaignList, EntityID: in.CampaignID})
	return true, nil
}
