package request

import "strings"

// SortDir оставляет только направление списка. Пустое и любое чужое значение — сначала новые.
func SortDir(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "asc") {
		return "asc"
	}
	return "desc"
}
