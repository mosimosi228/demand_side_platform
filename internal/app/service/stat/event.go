package stat

import "ad-network/demand/internal/domain"

// FormatOf переводит IsInApp в формат статы.
func FormatOf(inApp bool) Format {
	if inApp {
		return FormatInApp
	}
	return FormatInWeb
}

// Build собирает строку события из снимка. Spend только на биллинг модели оплаты.
func Build(snap Snapshot, kind Kind) Event {
	out := Event{Snapshot: snap, Kind: kind}
	switch kind {
	case KindShow:
		if snap.Payment != domain.PaymentPerShow {
			out.SpendMicros = 0
		}
	case KindClick:
		if snap.Payment != domain.PaymentPerClick {
			out.SpendMicros = 0
		}
	default:
		out.SpendMicros = 0
	}
	return out
}

// DailyOf ключ дневной строки без user_id и типа события.
func DailyOf(e Event) DailyKey {
	return DailyKey{
		Day:             e.Day,
		CampaignID:      e.CampaignID,
		CreativeID:      e.CreativeID,
		AuctionID:       e.AuctionID,
		SourceID:        e.SourceID,
		SiteID:          e.SiteID,
		CountryID:       e.CountryID,
		OSID:            e.OSID,
		DeviceModelID:   e.DeviceModelID,
		DeviceLangID:    e.DeviceLangID,
		ISPID:           e.ISPID,
		CarrierID:       e.CarrierID,
		ClientID:        e.ClientID,
		ClientVersionID: e.ClientVersionID,
		DeviceType:      e.DeviceType,
		IPv6:            e.IPv6,
		Mobile:          e.Mobile,
		Format:          e.Format,
		AuctionFormat:   e.AuctionFormat,
		Payment:         e.Payment,
	}
}
