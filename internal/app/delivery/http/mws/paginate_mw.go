package mws

import (
	"context"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/query"
	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/http_processor"
)

// Paginate reads page and limit and stores the offset for list handlers.
func Paginate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q query.Paginate
		if err := http_processor.GetSafeQuery(&q)(r); err != nil {
			_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "validation", err.Error()))
			return
		}
		ctx := r.Context()
		ctx = context.WithValue(ctx, pageKey, q.Page)
		ctx = context.WithValue(ctx, limitKey, q.Limit)
		ctx = context.WithValue(ctx, offsetKey, (q.Page-1)*q.Limit)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
