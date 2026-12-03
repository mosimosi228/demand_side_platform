package domain

import "fmt"

const HoursLen = 168

// Hours — недельная маска. Индекс день*24+час, понедельник = 0.
type Hours [21]byte

// AllHours — все 168 часов включены.
func AllHours() Hours {
	var h Hours
	for i := 0; i < HoursLen; i++ {
		h.set(i)
	}
	return h
}

// Parse читает 168 символов 0 и 1.
func ParseHours(s string) (Hours, error) {
	if len(s) != HoursLen {
		return Hours{}, fmt.Errorf("%w: hours length", ErrValidation)
	}
	var h Hours
	for i := 0; i < HoursLen; i++ {
		switch s[i] {
		case '1':
			h.set(i)
		case '0':
		default:
			return Hours{}, fmt.Errorf("%w: hours char", ErrValidation)
		}
	}
	return h, nil
}

// String пишет 168 символов 0 и 1.
func (h Hours) String() string {
	buf := make([]byte, HoursLen)
	for i := 0; i < HoursLen; i++ {
		if h.On(i) {
			buf[i] = '1'
		} else {
			buf[i] = '0'
		}
	}
	return string(buf)
}

// Allows — час включён. День 0 это понедельник, час 0–23.
func (h Hours) Allows(weekday, hour int) bool {
	if weekday < 0 || weekday > 6 || hour < 0 || hour > 23 {
		return false
	}
	return h.On(weekday*24 + hour)
}

// Count — сколько часов включено.
func (h Hours) Count() int {
	n := 0
	for i := 0; i < HoursLen; i++ {
		if h.On(i) {
			n++
		}
	}
	return n
}

// Shift сдвигает включённые часы на delta по кругу недели.
// Положительная delta переносит локальный час вперёд: пн 10:00 + 7 = пн 17:00.
func (h Hours) Shift(delta int) Hours {
	delta %= HoursLen
	if delta < 0 {
		delta += HoursLen
	}
	if delta == 0 {
		return h
	}
	var out Hours
	for i := 0; i < HoursLen; i++ {
		if h.On(i) {
			out.set((i + delta) % HoursLen)
		}
	}
	return out
}

// On сообщает, включён ли индекс 0–167.
func (h Hours) On(i int) bool {
	if i < 0 || i >= HoursLen {
		return false
	}
	return h[i/8]&(1<<uint(i%8)) != 0
}

func (h *Hours) set(i int) {
	h[i/8] |= 1 << uint(i%8)
}

// MondayIndex переводит time.Weekday в индекс сетки: понедельник = 0.
func MondayIndex(day int) int {
	return (day + 6) % 7
}
