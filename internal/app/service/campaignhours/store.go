package campaignhours

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/usersettings"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/mosimosi228/kit/eventbus"
)

// Save записывает маску кампании и обновляет каталог. Статус кампании не меняет.
func Save(ctx context.Context, campaignID uuid.UUID, mask string) error {
	if _, err := domain.ParseHours(strings.TrimSpace(mask)); err != nil {
		return err
	}
	if db.Q == nil {
		return errors.New("campaign hours: no db")
	}
	if err := db.Q.UpsertCampaignHours(ctx, mapping.UpsertCampaignHoursParams{
		CampaignID: campaignID,
		Hours:      strings.TrimSpace(mask),
	}); err != nil {
		return err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return err
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntityCampaignHours, EntityID: campaignID})
	return nil
}

// ShiftOwner переносит маску с пояса старого владельца на пояс нового.
func ShiftOwner(ctx context.Context, campaignID, fromOwner, toOwner uuid.UUID) error {
	if fromOwner == toOwner || db.Q == nil {
		return nil
	}
	row, err := db.Q.GetCampaignHours(ctx, campaignID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Q.UpsertCampaignHours(ctx, mapping.UpsertCampaignHoursParams{
				CampaignID: campaignID,
				Hours:      DefaultMask(),
			})
		}
		return err
	}
	next, err := ShiftMask(row.Hours, usersettings.Name(fromOwner), usersettings.Name(toOwner), time.Now())
	if err != nil {
		return err
	}
	return db.Q.UpsertCampaignHours(ctx, mapping.UpsertCampaignHoursParams{
		CampaignID: campaignID,
		Hours:      next,
	})
}

// SaveProfile пишет пояс человека и сдвигает маски его кампаний.
func SaveProfile(ctx context.Context, userID uuid.UUID, zone string) error {
	zone = strings.TrimSpace(zone)
	if userID == uuid.Nil || !domain.WholeHour(zone, time.Now().Year()) {
		return fmt.Errorf("%w: timezone", domain.ErrValidation)
	}
	if db.Q == nil {
		return errors.New("user settings: no db")
	}
	old := usersettings.Name(userID)
	owner := userID
	rows, err := db.Q.ListCampaignHoursByOwner(ctx, &owner)
	if err != nil {
		return err
	}
	masks := make([]string, len(rows))
	for i, row := range rows {
		if row != nil {
			masks[i] = row.Hours
		}
	}
	at := time.Now()
	shifted, err := ShiftAll(masks, old, zone, at)
	if err != nil {
		return err
	}
	err = db.InTx(ctx, func(q *mapping.Queries) error {
		if _, err := q.UpsertUserSettings(ctx, mapping.UpsertUserSettingsParams{
			UserID:   userID,
			Timezone: zone,
		}); err != nil {
			return err
		}
		for i, row := range rows {
			if row == nil {
				continue
			}
			if err := q.UpsertCampaignHours(ctx, mapping.UpsertCampaignHoursParams{
				CampaignID: row.CampaignID,
				Hours:      shifted[i],
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	usersettings.Put(userID, zone)
	if err := campaignstore.Reload(ctx); err != nil {
		return err
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntityUserSettings, EntityID: userID})
	return nil
}
