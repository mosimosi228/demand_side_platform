package mws

import "context"

type ctxKey string

const (
	pageKey   ctxKey = "page"
	limitKey  ctxKey = "limit"
	offsetKey ctxKey = "offset"
)

// Page возвращает запрошенную страницу или 1.
func Page(ctx context.Context) int {
	if v, ok := ctx.Value(pageKey).(int); ok && v > 0 {
		return v
	}
	return 1
}

// Limit возвращает размер страницы или 100.
func Limit(ctx context.Context) int {
	if v, ok := ctx.Value(limitKey).(int); ok && v > 0 {
		return v
	}
	return 100
}

// Offset возвращает SQL offset страницы.
func Offset(ctx context.Context) int {
	if v, ok := ctx.Value(offsetKey).(int); ok && v >= 0 {
		return v
	}
	return 0
}
