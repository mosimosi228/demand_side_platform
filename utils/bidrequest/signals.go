package bidrequest

import (
	"encoding/json"
	"strings"

	"github.com/prebid/openrtb/v20/adcom1"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Signals — ключи справочников одного запроса.
// Пустая строка значит, что значения нет, и в справочник оно не пишется.
type Signals struct {
	Country        string
	ISP            string
	Carrier        string
	OS             string
	OSV            string
	BrowserBase    string
	Browser        string
	BrowserVersion string
	Model          string
	Language       string
	DeviceType     uint64
	IsMobile       bool
	IsIPv6         bool
}

// SignalsOf читает ключи справочников из запроса.
func SignalsOf(bidRequest *openrtb2.BidRequest) Signals {
	signals := Signals{IsIPv6: IPv6(bidRequest)}

	if bidRequest == nil {
		return signals
	}

	if bidRequest.Device != nil {
		device := bidRequest.Device

		if device.Geo != nil {
			signals.Country = upper(device.Geo.Country)
		}

		isp, webview := deviceExtOf(device)
		signals.ISP = isp
		signals.Carrier = trim(device.Carrier)
		signals.OS = trim(device.OS)
		signals.OSV = versionKey(device.OSV)
		signals.Model = modelOf(device.Make, device.Model)
		signals.Language = lower(device.Language)

		if device.DeviceType > 0 {
			signals.DeviceType = uint64(device.DeviceType)
		}

		if device.ConnectionType != nil && *device.ConnectionType >= adcom1.ConnectionCellular {
			signals.IsMobile = true
		} else {
			// Не сотовая сеть: имя оператора из запроса в справочник не пишется.
			signals.Carrier = ""
		}

		browser, version, platform, suaModel := browserOf(device.SUA)

		if signals.OS == "" {
			signals.OS = platform
		}

		if signals.Model == "" {
			signals.Model = suaModel
		}

		signals.BrowserBase = browser
		signals.Browser = SuffixedName(browser, clientKind(IsInApp(bidRequest), webview))
		signals.BrowserVersion = versionKey(version)
	}

	return signals
}

// deviceExtOf читает isp и is_webview одним разбором.
// webview == nil — поля нет или значение не 0/1 и не true/false. Запрос из-за этого не теряется.
func deviceExtOf(device *openrtb2.Device) (isp string, webview *bool) {
	if device == nil || len(device.Ext) == 0 {
		return "", nil
	}

	var ext struct {
		ISP       string          `json:"isp"`
		IsWebview json.RawMessage `json:"is_webview"`
	}

	if err := json.Unmarshal(device.Ext, &ext); err != nil {
		return "", nil
	}

	return trim(ext.ISP), webviewOf(ext.IsWebview)
}

func webviewOf(raw json.RawMessage) *bool {
	value := strings.TrimSpace(string(raw))
	if value == "" || value == "null" {
		return nil
	}
	var flag bool
	switch value {
	case "1", "true":
		flag = true
	case "0", "false":
		flag = false
	default:
		return nil
	}
	return &flag
}

func browserOf(sua *openrtb2.UserAgent) (browser, version, platform, model string) {
	if sua == nil {
		return "", "", "", ""
	}

	if sua.Platform != nil {
		platform = trim(sua.Platform.Brand)
	}

	model = trim(sua.Model)

	for _, brand := range sua.Browsers {
		name := trim(brand.Brand)

		if name == "" || greaseBrand(name) {
			continue
		}

		return name, strings.Join(brand.Version, "."), platform, model
	}

	return "", "", platform, model
}

func greaseBrand(name string) bool {
	folded := strings.ToLower(name)

	return strings.Contains(folded, "not") && strings.Contains(folded, "brand")
}

func modelOf(make, model string) string {
	make = trim(make)
	model = trim(model)

	if make == "" {
		return model
	}

	if model == "" || strings.EqualFold(make, model) {
		return make
	}

	return make + " " + model
}

// versionKey оставляет первые две числовые части.
// Разделители — точка, подчёркивание и дефис. Буквы из части выбрасываются, нули в начале остаются.
// Цифр нет — пустая строка, в справочник она не пишется.
func versionKey(raw string) string {
	raw = trim(raw)
	if raw == "" {
		return ""
	}

	var parts [2]string
	n := 0
	start := 0
	take := func(end int) {
		if n == 2 {
			return
		}
		digits := digitsOf(raw[start:end])
		if digits == "" {
			return
		}
		parts[n] = digits
		n++
	}
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '.', '_', '-':
			take(i)
			start = i + 1
		}
	}
	take(len(raw))
	if n == 0 {
		return ""
	}
	if n == 1 {
		return parts[0]
	}
	return parts[0] + "." + parts[1]
}

func digitsOf(part string) string {
	var b strings.Builder
	for i := 0; i < len(part); i++ {
		if part[i] >= '0' && part[i] <= '9' {
			b.WriteByte(part[i])
		}
	}
	return b.String()
}

func trim(value string) string {
	return strings.TrimSpace(value)
}

func upper(value string) string {
	return strings.ToUpper(trim(value))
}

func lower(value string) string {
	return strings.ToLower(trim(value))
}
