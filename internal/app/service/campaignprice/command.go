package campaignprice

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/service/bidrule"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// Row — одна цена кампании. Пустой SpotID — цена всей площадки.
type Row struct {
	SiteID string  `json:"site_id"`
	SpotID string  `json:"spot_id"`
	Price  float64 `json:"price"`
}

// Prepare снимает пробелы и отвергает пустую площадку, ставку ниже 0.001 или не на шаге 0.0001 и повтор ключа.
func Prepare(in []Row) ([]Row, error) {
	out := make([]Row, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, row := range in {
		row.SiteID = strings.TrimSpace(row.SiteID)
		row.SpotID = strings.TrimSpace(row.SpotID)
		if row.SiteID == "" {
			return nil, fmt.Errorf("%w: площадка пустая", domain.ErrValidation)
		}
		if err := domain.RejectCampaignBid(row.Price, 0); err != nil {
			return nil, err
		}
		key := row.SiteID + "\x00" + row.SpotID
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("%w: такая площадка и спот уже есть", domain.ErrValidation)
		}
		seen[key] = struct{}{}
		out = append(out, row)
	}
	return out, nil
}

// List возвращает цены одной кампании. Пустой набор — пустой срез.
func List(ctx context.Context, campaignID uuid.UUID) ([]Row, error) {
	if db.Q == nil {
		return nil, errors.New("campaign price: no db")
	}
	rows, err := db.Q.ListCampaignPricesByCampaign(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	out := make([]Row, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, Row{SiteID: row.SiteID, SpotID: row.SpotID, Price: row.Price})
	}
	return out, nil
}

// Save заменяет все цены кампании, перечитывает память и рассылает сброс пирам.
func Save(ctx context.Context, campaignID uuid.UUID, rows []Row) error {
	prepared, err := Prepare(rows)
	if err != nil {
		return err
	}
	prices := make([]float64, len(prepared))
	for i, row := range prepared {
		prices[i] = row.Price
	}
	if err := bidrule.Cover(ctx, campaignID, prices...); err != nil {
		return err
	}
	if db.Q == nil {
		return errors.New("campaign price: no db")
	}
	err = db.InTx(ctx, func(q *mapping.Queries) error {
		if err := q.DeleteCampaignPricesByCampaign(ctx, campaignID); err != nil {
			return err
		}
		for _, row := range prepared {
			if _, err := q.CreateCampaignPrice(ctx, mapping.CreateCampaignPriceParams{
				CampaignID: campaignID,
				SiteID:     row.SiteID,
				SpotID:     row.SpotID,
				Price:      row.Price,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err = Reload(ctx); err != nil {
		return err
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntityCampaignPrice, EntityID: campaignID})
	return nil
}
