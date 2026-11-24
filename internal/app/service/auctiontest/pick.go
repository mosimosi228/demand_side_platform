package auctiontest

import (
	"fmt"
	"math/rand/v2"
)

func pickOne[T any](list []T) (T, bool) {
	var zero T
	if len(list) == 0 {
		return zero, false
	}
	return list[rand.IntN(len(list))], true
}

func formatFloat(v float64) string {
	return fmt.Sprintf("%.3f$", v)
}

func boolLabel(v bool) string {
	if v {
		return "да"
	}
	return "нет"
}

func inventoryLabel(inApp bool) string {
	if inApp {
		return "in-app"
	}
	return "in-web"
}

func pickString(specified string, list []string) (string, string) {
	if specified != "" {
		return specified, originSpecified
	}
	if v, ok := pickOne(list); ok {
		return v, originRandom
	}
	return "", originEmpty
}

func pickInt32(specified *int32, list []int32) (int32, string) {
	if specified != nil {
		return *specified, originSpecified
	}
	if v, ok := pickOne(list); ok {
		return v, originRandom
	}
	return 0, originEmpty
}

func pickBool(specified *bool) (bool, string) {
	if specified != nil {
		return *specified, originSpecified
	}
	v, _ := pickOne([]bool{false, true})
	return v, originRandom
}
