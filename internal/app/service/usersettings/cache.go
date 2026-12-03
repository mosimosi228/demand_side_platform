package usersettings

import (
	"context"
	"sync"

	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
)

var (
	mu       sync.RWMutex
	zones    = map[uuid.UUID]string{}
	fallback = "Europe/Moscow"
)

// SetFallback задаёт пояс, если у человека нет строки в user_settings.
func SetFallback(name string) {
	if name == "" {
		return
	}
	mu.Lock()
	fallback = name
	mu.Unlock()
}

// Fallback — пояс процесса, когда у владельца нет настройки.
func Fallback() string {
	mu.RLock()
	defer mu.RUnlock()
	return fallback
}

// Put кладёт пояс человека в память.
func Put(id uuid.UUID, zone string) {
	if id == uuid.Nil || zone == "" {
		return
	}
	mu.Lock()
	zones[id] = zone
	mu.Unlock()
}

// Lookup возвращает пояс, который человек сохранил.
func Lookup(id uuid.UUID) (string, bool) {
	mu.RLock()
	defer mu.RUnlock()
	zone, ok := zones[id]
	return zone, ok && zone != ""
}

// Name возвращает пояс человека или запасной пояс процесса.
func Name(id uuid.UUID) string {
	if zone, ok := Lookup(id); ok {
		return zone
	}
	return Fallback()
}

// Replace подменяет кэш целиком.
func Replace(next map[uuid.UUID]string) {
	mu.Lock()
	zones = next
	mu.Unlock()
}

// Reload читает user_settings. Без базы кэш пустеет.
func Reload(ctx context.Context) error {
	if db.Q == nil {
		Replace(map[uuid.UUID]string{})
		return nil
	}
	rows, err := db.Q.ListUserSettings(ctx)
	if err != nil {
		return err
	}
	next := make(map[uuid.UUID]string, len(rows))
	for _, row := range rows {
		if row == nil || row.Timezone == "" {
			continue
		}
		next[row.UserID] = row.Timezone
	}
	Replace(next)
	return nil
}
