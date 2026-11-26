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
)

// Lookup переводит значения запроса в уже существующие id справочников без записи в БД и кеш.
// Используется в тестовом прогоне, чтобы не создавать новые записи в справочниках.
func Lookup(ctx context.Context, signals bidrequest.Signals) (domain.BidRequestFacts, error) {
	facts := domain.BidRequestFacts{
		DeviceType:      signals.DeviceType,
		IsMobileNetwork: signals.IsMobile,
		IsIPv6:          signals.IsIPv6,
	}

	var err error

	if facts.Country, err = lookupOnly("country", signals.Country, func() (int64, error) {
		row, err := db.Q.GetTargetCountryByCode(ctx, signals.Country)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
		return facts, err
	}

	if facts.ISP, err = lookupOnly("isp", signals.ISP, func() (int64, error) {
		row, err := db.Q.GetTargetISPByName(ctx, signals.ISP)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
		return facts, err
	}

	if facts.Carrier, err = lookupOnly("carrier", signals.Carrier, func() (int64, error) {
		row, err := db.Q.GetTargetCarrierByName(ctx, signals.Carrier)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
		return facts, err
	}

	if facts.OS, err = lookupOnly("os", signals.OS, func() (int64, error) {
		row, err := db.Q.GetTargetOperatingSystemByName(ctx, signals.OS)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
		return facts, err
	}

	if facts.Client, err = lookupOnly("client", signals.Browser, func() (int64, error) {
		row, err := db.Q.GetTargetBrowserByName(ctx, signals.Browser)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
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
			return row.ID, nil
		}); err != nil {
			return facts, err
		}
	}

	if facts.DeviceModel, err = lookupOnly("device_model", signals.Model, func() (int64, error) {
		row, err := db.Q.GetTargetDeviceModelByName(ctx, signals.Model)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
		return facts, err
	}

	if facts.DeviceLang, err = lookupOnly("device_lang", signals.Language, func() (int64, error) {
		row, err := db.Q.GetTargetDeviceLanguageByCode(ctx, signals.Language)
		if err != nil || row == nil {
			return 0, err
		}
		return row.ID, nil
	}); err != nil {
		return facts, err
	}

	return facts, nil
}

func lookupOnly(dimension, key string, load func() (int64, error)) (uint64, error) {
	if key == "" {
		return 0, nil
	}
	if id, ok := peek(dimension, key); ok {
		return id, nil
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

	if db.Q == nil {
		return facts, nil
	}

	var err error

	if facts.Country, err = country(ctx, signals.Country); err != nil {
		return facts, err
	}

	if facts.ISP, err = isp(ctx, signals.ISP); err != nil {
		return facts, err
	}

	if facts.Carrier, err = carrier(ctx, signals.Carrier); err != nil {
		return facts, err
	}

	if facts.OS, err = operatingSystem(ctx, signals.OS); err != nil {
		return facts, err
	}

	if facts.Client, err = browser(ctx, signals.Browser); err != nil {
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

func country(ctx context.Context, code string) (uint64, error) {
	return cached("country", code, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetCountry(ctx, mapping.GetOrCreateTargetCountryParams{Code: code, Name: code})

		if err != nil || row == nil {
			return 0, err
		}

		return flag(row.ID)
	})
}

func isp(ctx context.Context, name string) (uint64, error) {
	return cached("isp", name, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetISP(ctx, name)

		if err != nil || row == nil {
			return 0, err
		}

		return flag(row.ID)
	})
}

func carrier(ctx context.Context, name string) (uint64, error) {
	return cached("carrier", name, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetCarrier(ctx, name)

		if err != nil || row == nil {
			return 0, err
		}

		return flag(row.ID)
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

		return flag(row.ID)
	})
}

func browser(ctx context.Context, name string) (uint64, error) {
	return cached("client", name, func() (uint64, error) {
		if err := ready(); err != nil {
			return 0, err
		}

		row, err := db.Q.GetOrCreateTargetBrowser(ctx, name)

		if err != nil || row == nil {
			return 0, err
		}

		return flag(row.ID)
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

		return flag(row.ID)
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
			return row.ID, nil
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
		return flag(row.ID)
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

		return flag(row.ID)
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

		return flag(row.ID)
	})
}

func ready() error {
	if db.Q == nil {
		return fmt.Errorf("%w: target dictionary", domain.ErrNotFound)
	}

	return nil
}

func flag(id int64) (uint64, error) {
	if id <= 0 {
		return 0, fmt.Errorf("%w: target id", domain.ErrValidation)
	}

	return uint64(id), nil
}
