package targetdict

import (
	"errors"
	"strings"
	"sync"

	"ad-network/demand/internal/domain"
)

// items — словарь в памяти. Попадание не читает базу.
// Значение — id или denied, если строка выключена.
var items sync.Map

type denied struct{}

func cacheKey(dimension, key string) string {
	return dimension + "\x00" + key
}

func peek(dimension, key string) (uint64, error, bool) {
	if key == "" {
		return 0, nil, false
	}
	return readCached(cacheKey(dimension, key))
}

func readCached(full string) (uint64, error, bool) {
	value, ok := items.Load(full)
	if !ok {
		return 0, nil, false
	}
	switch stored := value.(type) {
	case uint64:
		return stored, nil, true
	case denied:
		return 0, domain.ErrNoBid, true
	default:
		return 0, nil, false
	}
}

func cached(dimension, key string, load func() (uint64, error)) (uint64, error) {
	if key == "" {
		return 0, nil
	}

	full := cacheKey(dimension, key)
	if id, err, ok := readCached(full); ok {
		return id, err
	}

	id, err := load()
	if errors.Is(err, domain.ErrNoBid) {
		items.LoadOrStore(full, denied{})
		return 0, domain.ErrNoBid
	}
	if err != nil || id == 0 {
		return 0, err
	}

	actual, loaded := items.LoadOrStore(full, id)
	if !loaded {
		return id, nil
	}
	switch stored := actual.(type) {
	case uint64:
		return stored, nil
	case denied:
		return 0, domain.ErrNoBid
	default:
		return id, nil
	}
}

// Forget снимает ключ, чтобы следующий запрос прочитал статус из базы.
func Forget(dimension, key string) {
	if key == "" {
		return
	}
	items.Delete(cacheKey(dimension, key))
}

// ForgetAll очищает справочник в памяти. Нужен после разрыва кластерной шины:
// сообщения о смене статуса могли не дойти.
func ForgetAll() {
	items.Range(func(key, _ any) bool {
		items.Delete(key)
		return true
	})
}

// ForgetEntity снимает ключ из сообщения кластера. Формат: измерение, NUL, ключ.
// В ключе площадки свой NUL, поэтому режется только первый.
func ForgetEntity(raw string) {
	dimension, key, ok := strings.Cut(raw, "\x00")
	if !ok || dimension == "" || key == "" {
		return
	}
	Forget(dimension, key)
}

// Seed кладёт id в кэш. Тесты смотрят через Held, bid path сюда не ходит.
func Seed(dimension, key string, id uint64) {
	if dimension == "" || key == "" || id == 0 {
		return
	}
	items.Store(cacheKey(dimension, key), id)
}

// Held сообщает, что ключ есть в памяти: живой id или запомненный отказ.
func Held(dimension, key string) bool {
	_, _, ok := peek(dimension, key)
	return ok
}
