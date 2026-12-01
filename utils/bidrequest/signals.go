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

		signals.ISP = ispOf(device)
		signals.Carrier = trim(device.Carrier)
		signals.OS = trim(device.OS)
		signals.OSV = trim(device.OSV)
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

		signals.Browser = browser
		signals.BrowserVersion = version
	}

	return signals
}

func ispOf(device *openrtb2.Device) string {
	if device == nil || len(device.Ext) == 0 {
		return ""
	}

	var ext struct {
		ISP string `json:"isp"`
	}

	if err := json.Unmarshal(device.Ext, &ext); err != nil {
		return ""
	}

	return trim(ext.ISP)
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

func trim(value string) string {
	return strings.TrimSpace(value)
}

func upper(value string) string {
	return strings.ToUpper(trim(value))
}

func lower(value string) string {
	return strings.ToLower(trim(value))
}
