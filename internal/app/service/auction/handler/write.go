package handler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/auction/command"
	"ad-network/demand/internal/app/service/auction/query"
	"ad-network/demand/internal/app/service/auctionuser"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись аукционов.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityAuction, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:

			return create(ctx, b, msg)
		case domain.OpUpdate:

			return update(ctx, b, msg)
		case domain.OpDelete:

			return remove(ctx, b, msg)
		default:

			return nil, fmt.Errorf("auction: unknown op")
		}
	})

	b.RegisterFanout(domain.EntityAuction, func(msg eventbus.Message) {
		id, _ := msg.EntityID.(uuid.UUID)
		cache.InvalidateAuction(id)
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)

	if !ok {

		return nil, errors.New("auction: bad input")
	}
	title, err := ensureTitle(ctx, in.Format, in.Title, uuid.Nil, time.Time{}, true)
	if err != nil {
		return nil, err
	}
	row, err := db.Q.CreateAuction(ctx, mapping.CreateAuctionParams{
		Title:        title,
		Format:       in.Format,
		Type:         in.Type,
		Status:       in.Status,
		FloorPrice:   in.FloorPrice,
		IsFixedPrice: in.IsFixedPrice,
		PaymentModel: in.PaymentModel,
		RateWindow:   in.RateWindow,
		RateLimit:    in.RateLimit,
		Categories:   in.Categories,
		IsPrivate:    in.IsPrivate,
		ExternalID:   in.ExternalID,
	})

	if err != nil {

		return nil, db.MapWrite(err)
	}

	b.Fanout(eventbus.Message{Entity: domain.EntityAuction, EntityID: row.ID})

	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.UpdateInput)

	if !ok {

		return nil, errors.New("auction: bad input")
	}

	old, err := db.Q.GetAuction(ctx, in.ID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	title, err := ensureTitle(ctx, in.Format, in.Title, old.ID, old.CreatedAt, false)
	if err != nil {
		return nil, err
	}
	row, err := db.Q.UpdateAuction(ctx, mapping.UpdateAuctionParams{
		ID:           in.ID,
		Title:        title,
		Format:       in.Format,
		Type:         in.Type,
		Status:       in.Status,
		FloorPrice:   in.FloorPrice,
		IsFixedPrice: in.IsFixedPrice,
		PaymentModel: in.PaymentModel,
		RateWindow:   in.RateWindow,
		RateLimit:    in.RateLimit,
		Categories:   in.Categories,
		IsPrivate:    in.IsPrivate,
		ExternalID:   in.ExternalID,
	})

	if err != nil {

		return nil, db.MapRead(db.MapWrite(err))
	}

	if !old.IsPrivate && row.IsPrivate {
		if err := auctionuser.GrantOwners(ctx, row.ID); err != nil {
			return nil, err
		}
	}
	if old.IsPrivate && !row.IsPrivate {
		if err := auctionuser.Wipe(ctx, row.ID); err != nil {
			return nil, err
		}
	}

	b.Fanout(eventbus.Message{Entity: domain.EntityAuction, EntityID: row.ID})

	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)

	if !ok {

		return nil, errors.New("auction: bad input")
	}

	n, err := db.Q.DeleteAuction(ctx, in.ID)

	if err = db.Removed(n, err); err != nil {

		return nil, err
	}

	b.Fanout(eventbus.Message{Entity: domain.EntityAuction, EntityID: in.ID})

	return true, nil
}

func ensureTitle(ctx context.Context, format mapping.FormatType, title pgtype.Text, selfID uuid.UUID, created time.Time, fresh bool) (pgtype.Text, error) {
	if title.Valid && strings.TrimSpace(title.String) != "" {
		return pgtype.Text{String: strings.TrimSpace(title.String), Valid: true}, nil
	}
	rows, err := query.Stamps(ctx)
	if err != nil {
		return pgtype.Text{}, err
	}
	return pgtype.Text{String: command.TitleFor(format, rows, selfID, created, fresh), Valid: true}, nil
}
