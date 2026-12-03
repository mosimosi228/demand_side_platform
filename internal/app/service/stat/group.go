package stat

// NormalizeGroup разрешённый group_by отчёта. Пустой — date.
func NormalizeGroup(raw string) (string, bool) {
	switch raw {
	case "", "date":
		return "date", true
	case "hour":
		return "hour", true
	case "campaign", "creative", "auction", "source", "site", "country", "os",
		"device_model", "device_lang", "isp", "carrier", "client", "client_version",
		"format", "auction_format", "payment", "device_type", "is_ipv6", "is_mobile":
		return raw, true
	default:
		return "", false
	}
}
