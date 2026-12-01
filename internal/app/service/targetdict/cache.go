package targetdict

import "sync"

// items — словарь в памяти. Попадание не читает базу.
var items sync.Map

func peek(dimension, key string) (uint64, bool) {
	if key == "" {
		return 0, false
	}

	full := dimension + "\x00" + key

	if value, ok := items.Load(full); ok {
		return value.(uint64), true
	}

	return 0, false
}

func cached(dimension, key string, load func() (uint64, error)) (uint64, error) {
	if key == "" {
		return 0, nil
	}

	full := dimension + "\x00" + key

	if value, ok := items.Load(full); ok {
		return value.(uint64), nil
	}

	id, err := load()

	if err != nil || id == 0 {
		return 0, err
	}

	actual, _ := items.LoadOrStore(full, id)

	return actual.(uint64), nil
}

// Forget снимает ключ, чтобы следующий запрос прочитал статус из базы.
func Forget(dimension, key string) {
	if key == "" {
		return
	}

	items.Delete(dimension + "\x00" + key)
}
