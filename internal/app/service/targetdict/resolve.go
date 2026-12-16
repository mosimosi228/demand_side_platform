package targetdict

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"ad-network/demand/utils/bidrequest"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const sharedUnknown = "Unknown"

// ErrNoCountry means the bid request has no device.geo.country.
// It wraps ErrValidation so callers that only check validation still match,
// and the live auction turns it into a no-bid instead of HTTP 400.
var ErrNoCountry = fmt.Errorf("%w: country", domain.ErrValidation)

// Lookup переводит значения запроса в уже существующие id справочников без записи в БД и кеш.
// Используется в тестовом прогоне, чтобы не создавать новые записи в справочниках.
func Lookup(ctx context.Context, signals bidrequest.Signals) (domain.BidRequestFacts, error) {
	facts := domain.BidRequestFacts{
		DeviceType:      signals.DeviceType,
		IsMobileNetwork: signals.IsMobile,
		IsIPv6:          signals.IsIPv6,
	}
	if signals.Country == "" {
		return facts, ErrNoCountry
	}

	var err error

	if facts.Country, err = lookupOnly("country", signals.Country, func() (int64, error) {
		row, err := db.Q.GetTargetCountryByCode(ctx, signals.Country)
		if err != nil || row == nil {
			return 0, err
		}
		return live(row.ID, row.Status)
	}); err != nil {
		return facts, err
	}

	if signals.ISP == "" {
		facts.ISP, err = sharedPlace(ctx, "isp", false)
	} else {
		facts.ISP, err = lookupOnly("isp", placeKey(facts.Country, signals.ISP), func() (int64, error) {
			row, err := db.Q.GetTargetISP(ctx, mapping.GetTargetISPParams{Name: signals.ISP, CountryID: countryRef(facts.Country)})
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		})
	}
	if err != nil {
		return facts, err
	}

	if !signals.IsMobile {
		facts.Carrier, err = sharedPlace(ctx, "carrier", false)
	} else if signals.Carrier != "" {
		facts.Carrier, err = lookupOnly("carrier", placeKey(facts.Country, signals.Carrier), func() (int64, error) {
			row, err := db.Q.GetTargetCarrier(ctx, mapping.GetTargetCarrierParams{Name: signals.Carrier, CountryID: countryRef(facts.Country)})
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		})
	}
	if err != nil {
		return facts, err
	}

	if facts.OS, err = lookupOnly("os", signals.OS, func() (int64, error) {
		row, err := db.Q.GetTargetOperatingSystemByName(ctx, signals.OS)
		if err != nil || row == nil {
			return 0, err
		}
		return live(row.ID, row.Status)
	}); err != nil {
		return facts, err
	}

	if facts.OS > 0 && signals.OSV != "" {
		verKey := placeKey(facts.OS, signals.OSV)
		if facts.OSVersion, err = lookupOnly("os_version", verKey, func() (int64, error) {
			row, err := db.Q.GetTargetOperatingSystemVersion(ctx, mapping.GetTargetOperatingSystemVersionParams{
				OsID:    int64(facts.OS),
				Version: signals.OSV,
			})
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		}); err != nil {
			return facts, err
		}
	}

	if facts.Client, err = lookupBrowser(ctx, signals.Browser, signals.BrowserBase); err != nil {
		return facts, err
	}

	if facts.Client > 0 && signals.BrowserVersion != "" {
		verKey := fmt.Sprintf("%d\x00%s", facts.Client, signals.BrowserVersion)
		if facts.ClientVersion, err = lookupOnly("client_version", verKey, func() (int64, error) {
			row, err := db.Q.GetTargetBrowserVersion(ctx, mapping.GetTargetBrowserVersionParams{
				BrowserID: int64(facts.Client),
				Version:   signals.BrowserVersion,
			})
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		}); err != nil {
			return facts, err
		}
	}

	if facts.DeviceModel, err = lookupOnly("device_model", signals.Model, func() (int64, error) {
		row, err := db.Q.GetTargetDeviceModelByName(ctx, signals.Model)
		if err != nil || row == nil {
			return 0, err
		}
		return live(row.ID, row.Status)
	}); err != nil {
		return facts, err
	}

	if facts.DeviceLang, err = lookupOnly("device_lang", signals.Language, func() (int64, error) {
		row, err := db.Q.GetTargetDeviceLanguageByCode(ctx, signals.Language)
		if err != nil || row == nil {
			return 0, err
		}
		return live(row.ID, row.Status)
	}); err != nil {
		return facts, err
	}

	return facts, nil
}

func lookupOnly(dimension, key string, load func() (int64, error)) (uint64, error) {
	if key == "" {
		return 0, nil
	}
	if id, err, ok := peek(dimension, key); ok {
		return id, err
	}
	if db.Q == nil {
		return 0, nil
	}
	id, err := load()
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil || id <= 0 {
		return 0, err
	}
	return uint64(id), nil
}

// Resolve переводит значения запроса в id справочников.
// Известное значение читается из памяти. Новое пишется в таблицу и кладётся в кеш.
func Resolve(ctx context.Context, signals bidrequest.Signals) (domain.BidRequestFacts, error) {
	facts := domain.BidRequestFacts{
		DeviceType:      signals.DeviceType,
		IsMobileNetwork: signals.IsMobile,
		IsIPv6:          signals.IsIPv6,
	}
	if signals.Country == "" {
		return facts, ErrNoCountry
	}

	if db.Q == nil {
		return facts, nil
	}

	var err error

	if facts.Country, err = country(ctx, signals.Country); err != nil {
		return facts, err
	}

	if signals.ISP == "" {
		facts.ISP, err = sharedPlace(ctx, "isp", true)
	} else {
		facts.ISP, err = isp(ctx, facts.Country, signals.ISP)
	}
	if err != nil {
		return facts, err
	}

	if !signals.IsMobile {
		facts.Carrier, err = sharedPlace(ctx, "carrier", true)
	} else if signals.Carrier != "" {
		facts.Carrier, err = carrier(ctx, facts.Country, signals.Carrier)
	}
	if err != nil {
		return facts, err
	}

	if facts.OS, err = operatingSystem(ctx, signals.OS); err != nil {
		return facts, err
	}

	if facts.OSVersion, err = operatingSystemVersion(ctx, facts.OS, signals.OSV); err != nil {
		return facts, err
	}

	if facts.Client, err = browser(ctx, signals.Browser, signals.BrowserBase); err != nil {
		return facts, err
	}

	if facts.ClientVersion, err = browserVersion(ctx, facts.Client, signals.BrowserVersion); err != nil {
		return facts, err
	}

	if facts.DeviceModel, err = model(ctx, signals.Model); err != nil {
		return facts, err
	}

	if facts.DeviceLang, err = language(ctx, signals.Language); err != nil {
		return facts, err
	}

	return facts, nil
}

func sharedPlace(ctx context.Context, dimension string, write bool) (uint64, error) {
	const key = "shared"
	load := func() (int64, error) {
		switch dimension {
		case "isp":
			if write {
				row, err := db.Q.GetOrCreateTargetISP(ctx, mapping.GetOrCreateTargetISPParams{
					Name: sharedUnknown, CountryID: pgtype.Int8{},
				})
				if err != nil || row == nil {
					return 0, err
				}
				return live(row.ID, row.Status)
			}
			row, err := db.Q.GetTargetISP(ctx, mapping.GetTargetISPParams{Name: sharedUnknown, CountryID: pgtype.Int8{}})
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		default:
			if write {
				row, err := db.Q.GetOrCreateTargetCarrier(ctx, mapping.GetOrCreateTargetCarrierParams{
					Name: sharedUnknown, CountryID: pgtype.Int8{},
				})
				if err != nil || row == nil {
					return 0, err
				}
				return live(row.ID, row.Status)
			}
			row, err := db.Q.GetTargetCarrier(ctx, mapping.GetTargetCarrierParams{Name: sharedUnknown, CountryID: pgtype.Int8{}})
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		}
	}
	if !write {
		return lookupOnly(dimension, key, load)
	}
	return cached(dimension, key, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}
		id, err := load()
		if err != nil || id <= 0 {
			return 0, err
		}
		return uint64(id), nil
	})
}

func country(ctx context.Context, code string) (uint64, error) {
	return cached("country", code, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetCountry(ctx, mapping.GetOrCreateTargetCountryParams{Code: code, Name: code})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func isp(ctx context.Context, countryID uint64, name string) (uint64, error) {
	return cached("isp", placeKey(countryID, name), func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetISP(ctx, mapping.GetOrCreateTargetISPParams{
			Name:      name,
			CountryID: countryRef(countryID),
		})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func carrier(ctx context.Context, countryID uint64, name string) (uint64, error) {
	return cached("carrier", placeKey(countryID, name), func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetCarrier(ctx, mapping.GetOrCreateTargetCarrierParams{
			Name:      name,
			CountryID: countryRef(countryID),
		})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func operatingSystem(ctx context.Context, name string) (uint64, error) {
	return cached("os", name, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetOperatingSystem(ctx, name)

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func operatingSystemVersion(ctx context.Context, osID uint64, version string) (uint64, error) {
	if osID == 0 || version == "" {
		return 0, nil
	}

	return cached("os_version", placeKey(osID, version), func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetOperatingSystemVersion(ctx, mapping.GetOrCreateTargetOperatingSystemVersionParams{
			OsID:    int64(osID),
			Version: version,
		})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func lookupBrowser(ctx context.Context, name, base string) (uint64, error) {
	id, err := lookupBrowserName(ctx, name)
	if err != nil || id > 0 || base == "" || base == name {
		return id, err
	}
	return lookupBrowserName(ctx, base)
}

func lookupBrowserName(ctx context.Context, name string) (uint64, error) {
	return lookupOnly("client", name, func() (int64, error) {
		row, err := db.Q.GetTargetBrowserByName(ctx, name)
		if err != nil || row == nil {
			return 0, err
		}
		return live(row.ID, row.Status)
	})
}

func browser(ctx context.Context, name, base string) (uint64, error) {
	return cached("client", name, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.ClaimTargetBrowser(ctx, mapping.ClaimTargetBrowserParams{
			Name: name,
			Base: base,
		})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func model(ctx context.Context, name string) (uint64, error) {
	return cached("device_model", name, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetDeviceModel(ctx, name)

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

// Site возвращает id площадки (домен или bundle). write=false не создаёт строку.
func Site(ctx context.Context, value string, write bool) (uint64, error) {
	if !write {
		return lookupOnly("site", value, func() (int64, error) {
			row, err := db.Q.GetTargetSiteByValue(ctx, value)
			if err != nil || row == nil {
				return 0, err
			}
			return live(row.ID, row.Status)
		})
	}
	if db.Q == nil {
		return 0, nil
	}
	return cached("site", value, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}
		row, err := db.Q.GetOrCreateTargetSite(ctx, value)
		if err != nil || row == nil {
			return 0, err
		}
		return gate(row.ID, row.Status)
	})
}

func language(ctx context.Context, code string) (uint64, error) {
	return cached("device_lang", code, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetDeviceLanguage(ctx, mapping.GetOrCreateTargetDeviceLanguageParams{Code: code, Name: code})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func browserVersion(ctx context.Context, browserID uint64, version string) (uint64, error) {
	if browserID == 0 || version == "" {
		return 0, nil
	}

	key := fmt.Sprintf("%d\x00%s", browserID, version)

	return cached("client_version", key, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetBrowserVersion(ctx, mapping.GetOrCreateTargetBrowserVersionParams{
			BrowserID: int64(browserID),
			Version:   version,
		})

		if err != nil || row == nil {
			return 0, err
		}

		return gate(row.ID, row.Status)
	})
}

func ready() error {
	if db.Q == nil {
		return fmt.Errorf("%w: target dictionary", domain.ErrNotFound)
	}

	return nil
}

func live(id int64, status mapping.StatusType) (int64, error) {
	if status != mapping.StatusTypeActive {
		return 0, domain.ErrNoBid
	}

	return id, nil
}

func gate(id int64, status mapping.StatusType) (uint64, error) {
	n, err := live(id, status)

	if err != nil || n <= 0 {
		return 0, err
	}

	return flag(n)
}

func countryRef(id uint64) pgtype.Int8 {
	if id == 0 {
		return pgtype.Int8{}
	}

	return pgtype.Int8{Int64: int64(id), Valid: true}
}

func placeKey(parent uint64, name string) string {
	if name == "" {
		return ""
	}

	return fmt.Sprintf("%d\x00%s", parent, name)
}

func flag(id int64) (uint64, error) {
	if id <= 0 {
		return 0, fmt.Errorf("%w: target id", domain.ErrValidation)
	}

	return uint64(id), nil
}
