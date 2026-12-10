package handler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auctionuser"
	"ad-network/demand/internal/app/service/bidrule"
	"ad-network/demand/internal/app/service/campaign/command"
	"ad-network/demand/internal/app/service/campaign/query"
	"ad-network/demand/internal/app/service/campaignhours"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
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
	title, err := ensureTitle(ctx, in.OwnerID, in.Format, in.Title, uuid.Nil, time.Time{}, true)
	if err != nil {
		return nil, err
	}
	var row *mapping.Campaign
	err = db.InTx(ctx, func(q *mapping.Queries) error {
		var e error
		row, e = q.CreateCampaign(ctx, mapping.CreateCampaignParams{
			Title:                title,
			Format:               in.Format,
			Status:               in.Status,
			PaymentModel:         in.PaymentModel,
			CreativeRotationType: in.CreativeRotationType,
			Categories:           in.Categories,
			OwnerID:              &in.OwnerID,
			Cpm:                  in.CPM,
		})
		if e != nil {
			return e
		}
		return q.UpsertCampaignHours(ctx, mapping.UpsertCampaignHoursParams{
			CampaignID: row.ID,
			Hours:      campaignhours.DefaultMask(),
		})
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
	if in.Format != before.Format {
		return nil, fmt.Errorf("%w: формат не меняется", domain.ErrValidation)
	}
	if err := bidrule.Cover(ctx, in.ID, in.CPM); err != nil {
		return nil, err
	}
	title, err := ensureTitle(ctx, in.OwnerID, before.Format, in.Title, before.ID, before.CreatedAt, false)
	if err != nil {
		return nil, err
	}
	var row *mapping.Campaign
	if in.Any {
		row, err = db.Q.UpdateCampaignAny(ctx, mapping.UpdateCampaignAnyParams{
			ID:                   in.ID,
			Title:                title,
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
			Title:                title,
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
	oldOwner := uuid.Nil
	if before.OwnerID != nil {
		oldOwner = *before.OwnerID
	}
	if oldOwner != in.OwnerID {
		if err = campaignhours.ShiftOwner(ctx, row.ID, oldOwner, in.OwnerID); err != nil {
			return nil, err
		}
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

func ensureTitle(ctx context.Context, owner uuid.UUID, format mapping.FormatType, title pgtype.Text, selfID uuid.UUID, created time.Time, fresh bool) (pgtype.Text, error) {
	if title.Valid && strings.TrimSpace(title.String) != "" {
		return pgtype.Text{String: strings.TrimSpace(title.String), Valid: true}, nil
	}
	owned, err := query.OwnerCreated(ctx, owner)
	if err != nil {
		return pgtype.Text{}, err
	}
	return pgtype.Text{String: command.TitleFor(format, owned, selfID, created, fresh), Valid: true}, nil
}
