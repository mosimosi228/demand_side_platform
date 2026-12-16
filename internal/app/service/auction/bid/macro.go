package bid

import (
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// known — макросы, которые раскрываются из запроса. Регистр имени важен.
var known = map[string]struct{}{
	"cost":          {},
	"cpm":           {},
	"payment_model": {},
	"site_id":       {},
	"spot_id":       {},
	"domain":        {},
	"bundle":        {},
	"source":        {},
	"country":       {},
	"region":        {},
	"city":          {},
	"device_type":   {},
	"os":            {},
	"ua":            {},
}

var (
	tokenRe = regexp.MustCompile(`\{([a-z0-9_]+)\}`)
	braceRe = regexp.MustCompile(`\{[^{}]*\}`)
)

// Has сообщает, что в шаблоне есть известный макрос.
// Неизвестный {foo} запрос не нужен и ссылку на ставке не замораживает.
func Has(raw string) bool {
	for _, name := range tokenRe.FindAllStringSubmatch(raw, -1) {
		if _, ok := known[name[1]]; ok {
			return true
		}
	}
	return false
}

// Expand подставляет значения запроса. Нет значения — пустая строка.
// Неизвестный токен остаётся как написан. Значение кодируется как часть URL, пробел — %20.
func Expand(raw string, req *openrtb2.BidRequest, price float64, pay domain.Payment) string {
	if raw == "" || !tokenRe.MatchString(raw) {
		return raw
	}
	vals := valuesOf(req, price, pay)
	return tokenRe.ReplaceAllStringFunc(raw, func(match string) string {
		name := match[1 : len(match)-1]
		v, ok := vals[name]
		if !ok {
			return match
		}
		return enc(v)
	})
}

// TemplateURL проверяет ссылку, в которой макрос заменён на x.
// Пустая строка ссылкой не является.
func TemplateURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	probe := strings.ToLower(braceRe.ReplaceAllString(raw, "x"))
	u, err := url.Parse(probe)
	if err != nil || u.Scheme == "" {
		return false
	}
	if u.Scheme == "file" {
		return len(u.Path) > 0 && u.Path != "/"
	}
	return len(u.Host) > 0 || len(u.Fragment) > 0 || len(u.Opaque) > 0
}

func valuesOf(req *openrtb2.BidRequest, price float64, pay domain.Payment) map[string]string {
	traffic := bidrequest.TrafficOf(req)
	country, region, city, osName, ua := "", "", "", "", ""
	deviceType := ""
	if req != nil && req.Device != nil {
		device := req.Device
		if device.Geo != nil {
			country = strings.ToUpper(strings.TrimSpace(device.Geo.Country))
			region = device.Geo.Region
			city = device.Geo.City
		}
		if device.DeviceType > 0 {
			deviceType = strconv.Itoa(int(device.DeviceType))
		}
		osName = strings.TrimSpace(device.OS)
		ua = device.UA
	}
	return map[string]string{
		"cost":          formatCost(price),
		"cpm":           formatCPM(price),
		"payment_model": paymentName(pay),
		"site_id":       traffic.SiteID,
		"spot_id":       traffic.SpotID,
		"domain":        traffic.Domain,
		"bundle":        traffic.Bundle,
		"source":        strings.TrimSpace(bidrequest.SourceOf(req).ID),
		"country":       country,
		"region":        region,
		"city":          city,
		"device_type":   deviceType,
		"os":            osName,
		"ua":            ua,
	}
}

func formatCost(price float64) string {
	return formatDecimal(float64(budget.Micros(price)) / 1_000_000)
}

func formatCPM(price float64) string {
	if price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
		return "0"
	}
	return formatDecimal(price)
}

func formatDecimal(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func paymentName(pay domain.Payment) string {
	switch pay {
	case domain.PaymentPerShow:
		return "per_show"
	case domain.PaymentPerClick:
		return "per_click"
	default:
		return ""
	}
}

func enc(v string) string {
	return strings.ReplaceAll(url.QueryEscape(v), "+", "%20")
}
