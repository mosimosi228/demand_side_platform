package budget

import "math"

const microsPerDollar int64 = 1_000_000

// Micros переводит OpenRTB-цену (CPM за тысячу) в микро-доллары за один показ.
func Micros(price float64) int64 {
	if price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
		return 0
	}
	return int64(math.Round(price * 1000))
}

// DollarsToMicros переводит лимит из консоли (целые доллары) в микро-доллары.
func DollarsToMicros(dollars int64) int64 {
	if dollars <= 0 {
		return 0
	}
	return dollars * microsPerDollar
}
