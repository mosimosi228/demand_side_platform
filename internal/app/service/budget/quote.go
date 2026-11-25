package budget

import (
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

// Key — пара из OpenRTB, по которой ищут удержание.
type Key struct {
	RequestID string
	ImpID     string
}

// Ok сообщает, что ключ можно класть в nurl и в кольцо.
func (k Key) Ok() bool {
	return k.RequestID != "" && k.ImpID != ""
}

func (k Key) String() string {
	return k.RequestID + "\x00" + k.ImpID
}

// Quote — что занять на этой ставке. Нулевое поле лимит не трогает.
type Quote struct {
	BitID   uint32
	CampID  uuid.UUID
	Payment domain.Payment
	Limits  domain.Limits
	Money   int64
	Show    int64
	Click   int64
}

// Empty — ни один лимит на ставке не задан.
func (q Quote) Empty() bool {
	return q.Money == 0 && q.Show == 0 && q.Click == 0
}

// QuoteOf собирает занятие из лимитов кампании и цены, которую DSP уже поставил в ответ.
func QuoteOf(c domain.Campaign, price float64) Quote {
	q := Quote{
		BitID:   c.BitID,
		CampID:  c.ID,
		Payment: c.Payment,
		Limits:  c.Limits,
	}
	if c.Limits.Set&(domain.LimitMoneyDay|domain.LimitMoneyAll) != 0 {
		q.Money = Micros(price)
		if q.Money < 1 {
			q.Money = Micros(c.CPM)
		}
	}
	if c.Limits.Set&(domain.LimitShowDay|domain.LimitShowAll) != 0 {
		q.Show = 1
	}
	if c.Limits.Set&(domain.LimitClickDay|domain.LimitClickAll) != 0 {
		q.Click = 1
	}
	return q
}

func (q Quote) usesMoneyDay() bool { return q.Limits.Set&domain.LimitMoneyDay != 0 && q.Money > 0 }
func (q Quote) usesMoneyAll() bool { return q.Limits.Set&domain.LimitMoneyAll != 0 && q.Money > 0 }
func (q Quote) usesShowDay() bool  { return q.Limits.Set&domain.LimitShowDay != 0 && q.Show > 0 }
func (q Quote) usesShowAll() bool  { return q.Limits.Set&domain.LimitShowAll != 0 && q.Show > 0 }
func (q Quote) usesClickDay() bool { return q.Limits.Set&domain.LimitClickDay != 0 && q.Click > 0 }
func (q Quote) usesClickAll() bool { return q.Limits.Set&domain.LimitClickAll != 0 && q.Click > 0 }
