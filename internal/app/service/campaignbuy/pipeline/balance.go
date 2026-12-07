package pipeline

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/modules/finance/adapter"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type buyCamp struct {
	owner uuid.UUID
	cpm   float64
}

var loadBuyCampaign = func(ctx context.Context, id uuid.UUID) (buyCamp, error) {
	row, err := db.Q.GetCampaign(ctx, id)
	if err != nil {
		return buyCamp{}, err
	}
	out := buyCamp{cpm: row.Cpm}
	if row.OwnerID != nil {
		out.owner = *row.OwnerID
	}
	return out, nil
}

var coverPrice = func(ctx context.Context, user uuid.UUID, micros int64) (bool, int64, int64, error) {
	return adapter.Covers(ctx, user, micros)
}

// HasBalance — на счету владельца хватает на одну цену ставки.
// Свободный остаток и живые порции нод складываются. На bid path этот шаг не вызывается.
func HasBalance(ctx context.Context, state *State) error {
	camp, err := loadBuyCampaign(ctx, state.CampaignID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			state.Checks = append(state.Checks, Check{Code: "balance", OK: false, Detail: "Кампания не найдена"})
			return nil
		}
		return err
	}
	if camp.owner == uuid.Nil {
		state.Checks = append(state.Checks, Check{Code: "balance", OK: false, Detail: "У кампании нет владельца"})
		return nil
	}
	price := budget.Micros(camp.cpm)
	ok, free, leased, err := coverPrice(ctx, camp.owner, price)
	if err != nil {
		return err
	}
	detail := fmt.Sprintf("На счету владельца %s, ставка %s", dollarText(free+leased), dollarText(price))
	state.Checks = append(state.Checks, Check{Code: "balance", OK: ok, Detail: detail})
	return nil
}

func dollarText(micros int64) string {
	sign := ""
	if micros < 0 {
		sign = "-"
		micros = -micros
	}
	return fmt.Sprintf("%s%d.%06d$", sign, micros/1_000_000, micros%1_000_000)
}
