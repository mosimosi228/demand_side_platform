package budget

import (
	"sync/atomic"

	"github.com/google/uuid"
)

var live atomic.Pointer[Book]

// Set подменяет живой Book процесса. Nil выключает проверку лимита.
func Set(b *Book) {
	live.Store(b)
}

// Current — Book этого процесса. На тестах аукциона может быть nil.
func Current() *Book {
	return live.Load()
}

// Stopped — кампания локально вышла за лимит. Без Book никто не остановлен.
func Stopped(bitID uint32) bool {
	b := Current()
	if b == nil {
		return false
	}
	return b.Stopped(bitID)
}

// Take занимает Quote на ключе. Без Book ставка проходит.
func Take(key Key, q Quote) bool {
	b := Current()
	if b == nil {
		return true
	}
	return b.Take(key, q)
}

// ExtendWin, Release, Commit* зовут живой Book. Без него событие после ответа ничего не двигает.
func ExtendWin(key Key) {
	if b := Current(); b != nil {
		b.ExtendWin(key)
	}
}

func Release(key Key) {
	if b := Current(); b != nil {
		b.Release(key)
	}
}

func CommitShow(key Key) {
	if b := Current(); b != nil {
		b.CommitShow(key)
	}
}

func CommitClick(key Key) {
	if b := Current(); b != nil {
		b.CommitClick(key)
	}
}

// NoticesOf берёт advertise этого процесса, чтобы s указывал на владельца удержания.
func NoticesOf(key Key, creativeID uuid.UUID) Notices {
	if b := Current(); b != nil {
		return b.Notices(key, creativeID)
	}
	return BuildNotices("", key, creativeID)
}
