package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/nativeassettype/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись типов native-ассетов.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityNativeAssetType, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("native_asset_type: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("native_asset_type: bad input")
	}
	row, err := db.Q.CreateNativeAssetType(ctx, mapping.CreateNativeAssetTypeParams{
		AuctionID: &in.AuctionID,
		Code:      in.Code,
		Kind:      in.Kind,
		Name:      in.Name,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeAssetType, EntityID: row.ID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.UpdateInput)
	if !ok {
		return nil, errors.New("native_asset_type: bad input")
	}
	row, err := db.Q.UpdateNativeAssetType(ctx, mapping.UpdateNativeAssetTypeParams{
		ID:   in.ID,
		Name: in.Name,
	})
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeAssetType, EntityID: row.ID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("native_asset_type: bad input")
	}
	n, err := db.Q.DeleteNativeAssetType(ctx, in.ID)
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeAssetType, EntityID: in.ID})
	return true, nil
}
