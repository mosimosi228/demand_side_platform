package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/nativeasset/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись native-ассетов.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityNativeCreativeAsset, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("native_creative_asset: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("native_creative_asset: bad input")
	}
	row, err := db.Q.CreateNativeCreativeAsset(ctx, mapping.CreateNativeCreativeAssetParams{
		CreativeID:  in.CreativeID,
		AssetTypeID: in.AssetTypeID,
		Kind:        in.Kind,
		Position:    in.Position,
		Required:    in.Required,
		TextValue:   in.TextValue,
		NumberValue: in.NumberValue,
		ImageUrl:    in.ImageURL,
		ImageWidth:  in.ImageWidth,
		ImageHeight: in.ImageHeight,
		MimeType:    in.MimeType,
		VastUrl:     in.VastURL,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeAsset, EntityID: row.ID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.UpdateInput)
	if !ok {
		return nil, errors.New("native_creative_asset: bad input")
	}
	row, err := db.Q.UpdateNativeCreativeAsset(ctx, mapping.UpdateNativeCreativeAssetParams{
		ID:          in.ID,
		Position:    in.Position,
		Required:    in.Required,
		TextValue:   in.TextValue,
		NumberValue: in.NumberValue,
		ImageUrl:    in.ImageURL,
		ImageWidth:  in.ImageWidth,
		ImageHeight: in.ImageHeight,
		MimeType:    in.MimeType,
		VastUrl:     in.VastURL,
	})
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeAsset, EntityID: row.ID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("native_creative_asset: bad input")
	}
	n, err := db.Q.DeleteNativeCreativeAsset(ctx, in.ID)
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeAsset, EntityID: in.ID})
	return true, nil
}
