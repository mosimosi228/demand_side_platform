package bidrequest

import "strings"

// SiteValue — ключ площадки для статы: домен на in-web, bundle на in-app.
// OpenRTB site.id сюда не входит.
func SiteValue(inApp bool, domain, bundle string) string {
	if inApp {
		return strings.TrimSpace(bundle)
	}
	return strings.ToLower(strings.TrimSpace(domain))
}
