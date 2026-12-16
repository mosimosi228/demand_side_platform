package cluster

import (
	"context"
	"fmt"
	"log/slog"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/internal/app/service/campaignprice"
	"ad-network/demand/internal/app/service/targetdict"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	"ad-network/demand/internal/domain"
	infracache "ad-network/demand/internal/infra/cache"
	nsevent "ad-network/demand/internal/infra/eventbus"
	"github.com/google/uuid"
	kitevent "github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

var catalogEntities = []string{
	domain.EntityAuction,
	domain.EntityCampaign,
	domain.EntityCampaignAuction,
	domain.EntityCampaignLimit,
	domain.EntityCampaignHours,
	domain.EntityUserSettings,
	domain.EntityCreative,
	domain.EntityVideoCreativeSettings,
	domain.EntityURLCreativeSettings,
	domain.EntityDisplayCreativeSettings,
	domain.EntityNativeCreativeSettings,
	domain.EntityNativeCreativeEventtracker,
	domain.EntityNativeAssetType,
	domain.EntityNativeCreativeAsset,
	domain.EntityCampaignTarget,
	domain.EntityCampaignList,
	domain.EntityCampaignPrice,
	domain.EntitySource,
	domain.EntityTargetDict,
}

// Bind вешает NATS-издатель на локальный Fanout и обработчики пира на шину кластера.
func Bind(local *eventbuslocal.Bus, remote nsevent.Bus, name string) {
	if local == nil || remote == nil {
		return
	}
	for _, entity := range catalogEntities {
		e := entity
		local.RegisterFanout(e, func(msg kitevent.Message) {
			out := kitevent.Message{
				Entity:   msg.Entity,
				EntityID: msg.EntityID,
				Meta:     map[string]any{domain.MetaFrom: name},
			}
			if err := remote.Publish(context.Background(), out); err != nil {
				slog.Error("cluster nats publish", slog.String("entity", msg.Entity), slog.Any("err", err))
			}
		})
		remote.RegisterHandler(e, func(msg kitevent.Message) {
			Apply(name, msg)
		})
	}
}

// Apply сбрасывает кэш пира. Свой процесс (meta.from) уже сделал Work и Fanout.
func Apply(self string, msg kitevent.Message) {
	if fromOf(msg) == self && self != "" {
		return
	}
	ctx := context.Background()
	switch msg.Entity {
	case domain.EntityAuction, domain.EntityCampaignAuction:
		infracache.InvalidateAuction(idUUID(msg.EntityID))
	case domain.EntitySource:
		infracache.InvalidateSource(idString(msg.EntityID))
	case domain.EntityTargetDict:
		targetdict.ForgetEntity(idString(msg.EntityID))
	case domain.EntityCampaign:
		reloadStore(ctx)
		reloadFilter(ctx)
	case domain.EntityCampaignTarget:
		reloadFilter(ctx)
	case domain.EntityCampaignList:
		reloadLists(ctx)
	case domain.EntityCampaignPrice:
		reloadPrices(ctx)
	case domain.EntityCampaignLimit, domain.EntityCampaignHours, domain.EntityUserSettings, domain.EntityCreative,
		domain.EntityVideoCreativeSettings, domain.EntityURLCreativeSettings,
		domain.EntityDisplayCreativeSettings, domain.EntityNativeCreativeSettings,
		domain.EntityNativeCreativeEventtracker, domain.EntityNativeAssetType,
		domain.EntityNativeCreativeAsset:
		reloadStore(ctx)
	}
}

// ReloadAll после reconnect: каталоги из Postgres, LRU целиком.
func ReloadAll() {
	ctx := context.Background()
	reloadStore(ctx)
	reloadLists(ctx)
	reloadPrices(ctx)
	reloadFilter(ctx)
	infracache.InvalidateAll()
	targetdict.ForgetAll()
}

func reloadStore(ctx context.Context) {
	if err := campaignstore.Reload(ctx); err != nil {
		slog.Error("cluster campaignstore reload", slog.Any("err", err))
	}
}

func reloadLists(ctx context.Context) {
	if err := campaignlist.Reload(ctx); err != nil {
		slog.Error("cluster campaignlist reload", slog.Any("err", err))
	}
}

func reloadPrices(ctx context.Context) {
	if err := campaignprice.Reload(ctx); err != nil {
		slog.Error("cluster campaignprice reload", slog.Any("err", err))
	}
}

func reloadFilter(ctx context.Context) {
	if err := targetfilter.Reload(ctx); err != nil {
		slog.Error("cluster targetfilter reload", slog.Any("err", err))
	}
}

func fromOf(msg kitevent.Message) string {
	if msg.Meta == nil {
		return ""
	}
	from, _ := msg.Meta[domain.MetaFrom].(string)
	return from
}

func idUUID(id any) uuid.UUID {
	switch v := id.(type) {
	case uuid.UUID:
		return v
	case string:
		u, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil
		}
		return u
	default:
		return uuid.Nil
	}
}

func idString(id any) string {
	switch v := id.(type) {
	case string:
		return v
	case uuid.UUID:
		return v.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}
