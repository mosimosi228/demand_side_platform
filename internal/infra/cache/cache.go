package cache

import (
	"log/slog"
	"sync"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/cache"
)

// Page holds one cached page of rows and the total count.
type Page[T any] struct {
	Rows  []T
	Total int64
}

var (
	once    sync.Once
	auction *cache.LRUCache[uuid.UUID, domain.Auction]
	sources *cache.LRUCache[string, domain.Source]
)

// Init initializes the in-memory caches once.
func Init() {
	once.Do(func() {
		auction = cache.NewLRU[uuid.UUID, domain.Auction](10_000)
		sources = cache.NewLRU[string, domain.Source](100_000)
		slog.Info("cache initialized")
	})
}

// Auction returns a cached auction, loading it once on a miss.
func Auction(id uuid.UUID, load func() (domain.Auction, error)) (domain.Auction, error) {
	if auction == nil {
		return load()
	}

	return auction.GetOrLoad(id, load)
}

// InvalidateAuction drops one auction after a write.
func InvalidateAuction(id uuid.UUID) {
	if auction == nil || id == uuid.Nil {
		return
	}

	auction.Invalidate(id)
}

// Source returns a cached source, loading it once on a miss.
func Source(sourceID string, load func() (domain.Source, error)) (domain.Source, error) {
	if sources == nil {
		return load()
	}

	return sources.GetOrLoad(sourceID, load)
}

// PeekSource reads a cached source without triggering a load or write.
func PeekSource(sourceID string) (domain.Source, bool) {
	if sources == nil || sourceID == "" {
		return domain.Source{}, false
	}

	return sources.Get(sourceID)
}

// RememberSource replaces one cache entry. Moderation uses this, not GetOrLoad.
func RememberSource(source domain.Source) {
	if sources == nil || source.SourceID == "" {
		return
	}

	sources.Set(source.SourceID, source)
}

// InvalidateSource drops one source from the cache.
func InvalidateSource(sourceID string) {
	if sources == nil || sourceID == "" {
		return
	}

	sources.Invalidate(sourceID)
}
