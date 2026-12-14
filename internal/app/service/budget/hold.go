package budget

import (
	"hash/maphash"
	"time"

	"ad-network/demand/internal/domain"
)

var holdSeed = maphash.MakeSeed()

func holdKey(s string) uint64 {
	return maphash.String(holdSeed, s)
}

type places struct {
	moneyDay int
	moneyAll int
	showDay  int
	showAll  int
	clickDay int
	clickAll int
}

type slot struct {
	key       Key
	bitID     uint32
	day       time.Time
	payment   domain.Payment
	quote     Quote
	openMoney int64
	openShow  int64
	openClick int64
	until     int64
	seenWin   bool
	seenLoss  bool
	seenShow  bool
	seenClick bool
	closed    bool
	place     places
}
