package budget

import (
	"sync/atomic"

	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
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

// NoticesOf берёт public host этого процесса.
func NoticesOf(req *openrtb2.BidRequest, key Key, creativeID uuid.UUID) Notices {
	if b := Current(); b != nil {
		return b.Notices(req, key, creativeID)
	}
	return Notices{}
}

// PublicOrigin — scheme и host из budget.public, без схемы конкретного бида.
func PublicOrigin() string {
	b := Current()
	if b == nil || b.settings.PublicScheme == "" || b.settings.PublicHost == "" {
		return ""
	}
	return b.settings.PublicScheme + "://" + b.settings.PublicHost
}

// PublicBaseOf — origin ссылок бида из настроек этого процесса.
func PublicBaseOf(req *openrtb2.BidRequest) string {
	if b := Current(); b != nil {
		return PublicBase(b.settings.PublicHost, req)
	}
	return ""
}

// SecureFlag — imp.secure по схеме budget.public. nil, если схема не задана.
func SecureFlag() *int8 {
	b := Current()
	if b == nil {
		return nil
	}
	var v int8
	switch b.settings.PublicScheme {
	case "http":
		v = 0
	case "https":
		v = 1
	default:
		return nil
	}
	return &v
}
