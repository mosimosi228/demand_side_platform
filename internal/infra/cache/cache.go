package cache

import (
	"log/slog"
	"sync"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/ratelimit"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/cache"
)

// Page — одна закешированная страница строк и общее число.
type Page[T any] struct {
	Rows  []T
	Total int64
}

var (
	once    sync.Once
	auction *cache.LRUCache[uuid.UUID, domain.Auction]
	sources *cache.LRUCache[string, domain.Source]
)

// Init один раз создаёт кеши в памяти.
func Init() {
	once.Do(func() {
		auction = cache.NewLRU[uuid.UUID, domain.Auction](10_000)
		sources = cache.NewLRU[string, domain.Source](100_000)
		slog.Info("cache initialized")
	})
}

// Auction возвращает аукцион из кеша; при промахе загружает его один раз.
func Auction(id uuid.UUID, load func() (domain.Auction, error)) (domain.Auction, error) {
	if auction == nil {
		return load()
	}

	return auction.GetOrLoad(id, load)
}

// InvalidateAuction снимает один аукцион из кеша после записи.
func InvalidateAuction(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	if auction != nil {
		auction.Invalidate(id)
	}
	ratelimit.Forget(id)
}

// Source возвращает источник из кеша; при промахе загружает его один раз.
func Source(sourceID string, load func() (domain.Source, error)) (domain.Source, error) {
	if sources == nil {
		return load()
	}

	return sources.GetOrLoad(sourceID, load)
}

// PeekSource читает источник из кеша без загрузки и записи.
func PeekSource(sourceID string) (domain.Source, bool) {
	if sources == nil || sourceID == "" {
		return domain.Source{}, false
	}

	return sources.Get(sourceID)
}

// RememberSource подменяет одну запись в кеше. Модерация пользуется этим, а не GetOrLoad.
func RememberSource(source domain.Source) {
	if sources == nil || source.SourceID == "" {
		return
	}

	sources.Set(source.SourceID, source)
}

// InvalidateSource снимает один источник из кеша.
func InvalidateSource(sourceID string) {
	if sources == nil || sourceID == "" {
		return
	}

	sources.Invalidate(sourceID)
}

// InvalidateAll снимает LRU аукционов и источников. После reconnect NATS каталог читают заново.
func InvalidateAll() {
	if auction != nil {
		auction.InvalidateAll()
	}
	if sources != nil {
		sources.InvalidateAll()
	}
}
