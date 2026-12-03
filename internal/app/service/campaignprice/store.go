package campaignprice

import "sync"

var (
	mu      sync.RWMutex
	current = map[uint32]map[string]map[string]float64{}
)

// Replace подменяет весь набор цен в памяти.
// Внутренняя карта: площадка → спот → цена. Пустой спот — цена всей площадки.
func Replace(next map[uint32]map[string]map[string]float64) {
	if next == nil {
		next = map[uint32]map[string]map[string]float64{}
	}
	mu.Lock()
	current = next
	mu.Unlock()
}

// Lookup ищет цену кампании. Сначала пара площадка+спот, затем цена всей площадки.
// Пустая площадка не совпадает ни с одной строкой.
func Lookup(bitID uint32, siteID, spotID string) (float64, bool) {
	if siteID == "" {
		return 0, false
	}
	mu.RLock()
	sites := current[bitID]
	mu.RUnlock()
	prices := sites[siteID]
	if prices == nil {
		return 0, false
	}
	if spotID != "" {
		if price, ok := prices[spotID]; ok {
			return price, true
		}
	}
	price, ok := prices[""]
	return price, ok
}
