package mws

import "context"

type ctxKey string

const (
	pageKey   ctxKey = "page"
	limitKey  ctxKey = "limit"
	offsetKey ctxKey = "offset"
)

// Page returns the requested page, or 1.
func Page(ctx context.Context) int {
	if v, ok := ctx.Value(pageKey).(int); ok && v > 0 {
		return v
	}
	return 1
}

// Limit returns the page size, or 100.
func Limit(ctx context.Context) int {
	if v, ok := ctx.Value(limitKey).(int); ok && v > 0 {
		return v
	}
	return 100
}

// Offset returns the SQL offset for the page.
func Offset(ctx context.Context) int {
	if v, ok := ctx.Value(offsetKey).(int); ok && v >= 0 {
		return v
	}
	return 0
}
