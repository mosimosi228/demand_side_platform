package campaignstore

import (
	"sync"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

var (
	mu      sync.RWMutex
	current = map[uint32]domain.Campaign{}
	urls    = map[uuid.UUID]string{}
	pays    = map[uuid.UUID]domain.Payment{}
)

// Replace подменяет всё хранилище кампаний в памяти, индексированное по bit_id.
func Replace(next map[uint32]domain.Campaign) {
	if next == nil {
		next = map[uint32]domain.Campaign{}
	}
	mu.Lock()
	current = next
	indexCreativesLocked()
	mu.Unlock()
}

// Set кладёт одно DTO кампании по bit_id, не сбрасывая остальные.
func Set(campaign domain.Campaign) {
	mu.Lock()
	next := make(map[uint32]domain.Campaign, len(current)+1)
	for id, row := range current {
		next[id] = row
	}
	next[campaign.BitID] = campaign
	current = next
	indexCreativesLocked()
	mu.Unlock()
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func indexCreativesLocked() {
	next := make(map[uuid.UUID]string)
	nextPay := make(map[uuid.UUID]domain.Payment)
	put := func(id uuid.UUID, landing string, pay domain.Payment) {
		if landing != "" {
			next[id] = landing
		}
		if pay != 0 {
			nextPay[id] = pay
		}
	}
	for _, c := range current {
		for _, cr := range c.Display {
			put(cr.ID, firstNonEmpty(cr.RedirectURL, cr.TargetURL), c.Payment)
		}
		for _, cr := range c.Video {
			put(cr.ID, firstNonEmpty(cr.RedirectURL, cr.TargetURL), c.Payment)
		}
		for _, cr := range c.Native {
			put(cr.ID, firstNonEmpty(cr.LinkURL, cr.TargetURL), c.Payment)
		}
		for _, cr := range c.URL {
			put(cr.ID, firstNonEmpty(cr.RedirectURL, cr.TargetURL), c.Payment)
		}
	}
	urls = next
	pays = nextPay
}

// Get возвращает DTO кампании, сохранённый для bitID.
func Get(bitID uint32) (domain.Campaign, bool) {
	mu.RLock()
	row, ok := current[bitID]
	mu.RUnlock()
	return row, ok
}

// ByID ищет кампанию по uuid.
func ByID(id uuid.UUID) (domain.Campaign, bool) {
	mu.RLock()
	defer mu.RUnlock()
	for _, row := range current {
		if row.ID == id {
			return row, true
		}
	}
	return domain.Campaign{}, false
}

// All копирует кампании для старта Book и Reload лимитов.
func All() []domain.Campaign {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]domain.Campaign, 0, len(current))
	for _, c := range current {
		out = append(out, c)
	}
	return out
}

// TargetURL — посадочная креатива из памяти. URL из запроса клика сюда не берём.
func TargetURL(id uuid.UUID) (string, bool) {
	mu.RLock()
	u, ok := urls[id]
	mu.RUnlock()
	return u, ok && u != ""
}

// PaymentOf — модель оплаты кампании креатива.
func PaymentOf(id uuid.UUID) domain.Payment {
	mu.RLock()
	p := pays[id]
	mu.RUnlock()
	return p
}
