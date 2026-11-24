package dicts

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/targetdict"
	"ad-network/demand/utils/bidrequest"
)

// Collect записывает id справочников для запроса.
// Значение, уже виденное в этом процессе, читается из памяти.
// В тестовом режиме (trace != nil) новые записи в БД не создаются.
func Collect(ctx context.Context, current *state) error {
	signals := bidrequest.SignalsOf(current.Bid)
	var (
		facts = current.Facts
		err   error
	)
	if trace.From(ctx) != nil {
		facts, err = targetdict.Lookup(ctx, signals)
	} else {
		facts, err = targetdict.Resolve(ctx, signals)
	}

	if err != nil {
		return err
	}

	facts.IsInApp = bidrequest.IsInApp(current.Bid)
	current.Facts = facts

	return nil
}
