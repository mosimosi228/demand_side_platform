package budget

import (
	"context"
	"errors"
	"time"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Postgres — общий остаток. Горячий путь бида сюда не ходит: только тик, старт и остановка.
type Postgres struct{}

// Grant забирает не больше leftover и не больше запроса. Пустые срезы в unnest не шлём.
func (Postgres) Grant(ctx context.Context, asks []Ask) ([]Ask, error) {
	got := map[uuid.UUID]Ask{}
	put := func(id uuid.UUID, fn func(*Ask)) {
		a := got[id]
		a.CampaignID = id
		fn(&a)
		got[id] = a
	}
	ids, vs := split(asks, func(a Ask) int64 { return a.MoneyDay })
	if len(ids) > 0 {
		rows, err := db.Q.GrantMoneyDay(ctx, mapping.GrantMoneyDayParams{Column1: ids, Column2: vs})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			id, take := r.CampaignID, asInt64(r.Take)
			put(id, func(a *Ask) { a.MoneyDay = take })
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.MoneyAll })
	if len(ids) > 0 {
		rows, err := db.Q.GrantMoneyAll(ctx, mapping.GrantMoneyAllParams{Column1: ids, Column2: vs})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			id, take := r.CampaignID, asInt64(r.Take)
			put(id, func(a *Ask) { a.MoneyAll = take })
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ShowDay })
	if len(ids) > 0 {
		rows, err := db.Q.GrantShowDay(ctx, mapping.GrantShowDayParams{Column1: ids, Column2: vs})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			id, take := r.CampaignID, asInt64(r.Take)
			put(id, func(a *Ask) { a.ShowDay = take })
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ShowAll })
	if len(ids) > 0 {
		rows, err := db.Q.GrantShowAll(ctx, mapping.GrantShowAllParams{Column1: ids, Column2: vs})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			id, take := r.CampaignID, asInt64(r.Take)
			put(id, func(a *Ask) { a.ShowAll = take })
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ClickDay })
	if len(ids) > 0 {
		rows, err := db.Q.GrantClickDay(ctx, mapping.GrantClickDayParams{Column1: ids, Column2: vs})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			id, take := r.CampaignID, asInt64(r.Take)
			put(id, func(a *Ask) { a.ClickDay = take })
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ClickAll })
	if len(ids) > 0 {
		rows, err := db.Q.GrantClickAll(ctx, mapping.GrantClickAllParams{Column1: ids, Column2: vs})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			id, take := r.CampaignID, asInt64(r.Take)
			put(id, func(a *Ask) { a.ClickAll = take })
		}
	}
	out := make([]Ask, 0, len(got))
	for _, a := range got {
		out = append(out, a)
	}
	return out, nil
}

func split(asks []Ask, field func(Ask) int64) ([]uuid.UUID, []int64) {
	var ids []uuid.UUID
	var vs []int64
	for _, a := range asks {
		if v := field(a); v > 0 {
			ids = append(ids, a.CampaignID)
			vs = append(vs, v)
		}
	}
	return ids, vs
}

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int32:
		return int64(x)
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case pgtype.Int8:
		if x.Valid {
			return x.Int64
		}
	}
	return 0
}

func (Postgres) Return(ctx context.Context, asks []Ask) error {
	ids, vs := split(asks, func(a Ask) int64 { return a.MoneyDay })
	if len(ids) > 0 {
		if err := db.Q.ReturnMoneyDay(ctx, mapping.ReturnMoneyDayParams{Column1: ids, Column2: vs}); err != nil {
			return err
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.MoneyAll })
	if len(ids) > 0 {
		if err := db.Q.ReturnMoneyAll(ctx, mapping.ReturnMoneyAllParams{Column1: ids, Column2: vs}); err != nil {
			return err
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ShowDay })
	if len(ids) > 0 {
		if err := db.Q.ReturnShowDay(ctx, mapping.ReturnShowDayParams{Column1: ids, Column2: vs}); err != nil {
			return err
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ShowAll })
	if len(ids) > 0 {
		if err := db.Q.ReturnShowAll(ctx, mapping.ReturnShowAllParams{Column1: ids, Column2: vs}); err != nil {
			return err
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ClickDay })
	if len(ids) > 0 {
		if err := db.Q.ReturnClickDay(ctx, mapping.ReturnClickDayParams{Column1: ids, Column2: vs}); err != nil {
			return err
		}
	}
	ids, vs = split(asks, func(a Ask) int64 { return a.ClickAll })
	if len(ids) > 0 {
		if err := db.Q.ReturnClickAll(ctx, mapping.ReturnClickAllParams{Column1: ids, Column2: vs}); err != nil {
			return err
		}
	}
	return nil
}

func (Postgres) RollDay(ctx context.Context, day time.Time) (int64, error) {
	return db.Q.RollBudgetDay(ctx, pgDate(day))
}

func (Postgres) SetLeft(ctx context.Context, row Row) error {
	return db.Q.UpsertCampaignBudget(ctx, mapping.UpsertCampaignBudgetParams{
		CampaignID:   row.CampaignID,
		MoneyDayLeft: pgInt(row.MoneyDay),
		MoneyAllLeft: pgInt(row.MoneyAll),
		ShowDayLeft:  pgInt(row.ShowDay),
		ShowAllLeft:  pgInt(row.ShowAll),
		ClickDayLeft: pgInt(row.ClickDay),
		ClickAllLeft: pgInt(row.ClickAll),
		BudgetDay:    pgDate(row.Day),
	})
}

func (Postgres) Get(ctx context.Context, id uuid.UUID) (Row, error) {
	if db.Q == nil {
		return Row{CampaignID: id}, nil
	}
	r, err := db.Q.GetCampaignBudget(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Row{CampaignID: id}, nil
		}
		return Row{CampaignID: id}, err
	}
	if r == nil {
		return Row{CampaignID: id}, nil
	}
	return rowFrom(r), nil
}

func (Postgres) List(ctx context.Context) ([]Row, error) {
	rows, err := db.Q.ListCampaignBudgets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Row, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		out = append(out, rowFrom(r))
	}
	return out, nil
}

func rowFrom(r *mapping.CampaignBudget) Row {
	return Row{
		CampaignID: r.CampaignID,
		MoneyDay:   fromInt(r.MoneyDayLeft),
		MoneyAll:   fromInt(r.MoneyAllLeft),
		ShowDay:    fromInt(r.ShowDayLeft),
		ShowAll:    fromInt(r.ShowAllLeft),
		ClickDay:   fromInt(r.ClickDayLeft),
		ClickAll:   fromInt(r.ClickAllLeft),
		Day:        r.BudgetDay.Time,
	}
}

func (Postgres) Seed(ctx context.Context, day time.Time) error {
	return db.Q.SeedCampaignBudget(ctx, pgDate(day))
}

func pgInt(p *int64) pgtype.Int8 {
	if p == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *p, Valid: true}
}

func fromInt(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	x := v.Int64
	return &x
}

func pgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}
