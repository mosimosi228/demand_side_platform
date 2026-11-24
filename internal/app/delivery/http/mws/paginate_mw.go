package mws

import (
	"context"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/query"
	"github.com/mosimosi228/kit/http_processor"
)

// Paginate читает page и limit и кладёт offset для обработчиков списков.
func Paginate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q query.Paginate
		if err := http_processor.GetSafeQuery(&q)(r); err != nil {
			answer.Validation(w, r, err)
			return
		}
		ctx := r.Context()
		ctx = context.WithValue(ctx, pageKey, q.Page)
		ctx = context.WithValue(ctx, limitKey, q.Limit)
		ctx = context.WithValue(ctx, offsetKey, (q.Page-1)*q.Limit)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
