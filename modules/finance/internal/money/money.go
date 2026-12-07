package money

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

const MicrosPerDollar int64 = 1_000_000

// Parse переводит десятичную строку долларов в микродоллары.
// Седьмой знак после запятой округляется. Отрицательное число — ошибка.
func Parse(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("amount is empty")
	}
	if strings.HasPrefix(s, "+") {
		s = strings.TrimSpace(s[1:])
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("amount is negative")
	}
	if strings.Count(s, ".") > 1 {
		return 0, fmt.Errorf("amount is not decimal")
	}
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" {
		whole = "0"
	}
	if !digits(whole) || (frac != "" && !digits(frac)) {
		return 0, fmt.Errorf("amount is not decimal")
	}
	var dollars int64
	for _, c := range whole {
		dollars = dollars*10 + int64(c-'0')
		if dollars < 0 {
			return 0, fmt.Errorf("amount overflows")
		}
	}
	if dollars > math.MaxInt64/MicrosPerDollar {
		return 0, fmt.Errorf("amount overflows")
	}
	micros := dollars * MicrosPerDollar
	if frac == "" {
		return micros, nil
	}
	roundUp := false
	if len(frac) > 6 {
		roundUp = frac[6] >= '5'
		frac = frac[:6]
	}
	for len(frac) < 6 {
		frac += "0"
	}
	var part int64
	for _, c := range frac {
		part = part*10 + int64(c-'0')
	}
	if roundUp {
		part++
	}
	if part >= MicrosPerDollar {
		micros += MicrosPerDollar
		part = 0
	}
	if micros > math.MaxInt64-part {
		return 0, fmt.Errorf("amount overflows")
	}
	return micros + part, nil
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return true
}

// Format пишет микродоллары десятичной строкой с шестью знаками.
func Format(micros int64) string {
	sign := ""
	if micros < 0 {
		sign = "-"
		micros = -micros
	}
	dollars := micros / MicrosPerDollar
	part := micros % MicrosPerDollar
	return fmt.Sprintf("%s%d.%06d", sign, dollars, part)
}

// Dollars — вид для текста проверки покупки: 0.000$ или больше знаков, если сумма меньше цента.
func Dollars(micros int64) string {
	raw := Format(micros)
	if micros < 0 {
		return raw + "$"
	}
	trimmed := strings.TrimRight(raw, "0")
	trimmed = strings.TrimRight(trimmed, ".")
	if !strings.Contains(trimmed, ".") {
		return trimmed + ".000$"
	}
	frac := trimmed[strings.Index(trimmed, ".")+1:]
	for len(frac) < 3 {
		trimmed += "0"
		frac += "0"
	}
	return trimmed + "$"
}
