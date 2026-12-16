package targetdict

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	kitevent "github.com/mosimosi228/kit/eventbus"
)

const (
	dimCountry       = "country"
	dimISP           = "isp"
	dimCarrier       = "carrier"
	dimOS            = "os"
	dimOSVersion     = "os_version"
	dimClient        = "client"
	dimDeviceModel   = "device_model"
	dimDeviceLang    = "device_lang"
	dimClientVersion = "client_version"
)

// Entry — строка справочника на вкладке. id нужен для правки, в колонках его нет.
type Entry struct {
	ID      int64  `json:"id"`
	Code    string `json:"code,omitempty"`
	Name    string `json:"name,omitempty"`
	Value   string `json:"value,omitempty"`
	Browser string `json:"browser,omitempty"`
	OS      string `json:"os,omitempty"`
	Version string `json:"version,omitempty"`
	Status  string `json:"status,omitempty"`
}

// Search возвращает страницу уже существующих строк одного справочника.
// parent — id страны, ОС или браузера. 0 не фильтрует.
func Search(ctx context.Context, dimension, q string, parent int64, limit, offset int) ([]Entry, int64, error) {
	if !known(dimension) {
		return nil, 0, fmt.Errorf("%w: dimension", domain.ErrValidation)
	}

	if err := ready(); err != nil {
		return nil, 0, err
	}

	q = likeQuery(q)
	rowLimit, rowOffset := bounds(limit, offset)

	switch dimension {
	case dimCountry:
		return searchCountries(ctx, q, rowLimit, rowOffset)
	case dimISP:
		return searchISPs(ctx, q, parent, rowLimit, rowOffset)
	case dimCarrier:
		return searchCarriers(ctx, q, parent, rowLimit, rowOffset)
	case dimOS:
		return searchSystems(ctx, q, rowLimit, rowOffset)
	case dimOSVersion:
		return searchOSVersions(ctx, q, parent, rowLimit, rowOffset)
	case dimClient:
		return searchBrowsers(ctx, q, rowLimit, rowOffset)
	case dimDeviceModel:
		return searchModels(ctx, q, rowLimit, rowOffset)
	case dimDeviceLang:
		return searchLanguages(ctx, q, rowLimit, rowOffset)
	case dimClientVersion:
		return searchVersions(ctx, q, parent, rowLimit, rowOffset)
	default:
		return nil, 0, fmt.Errorf("%w: dimension", domain.ErrValidation)
	}
}

// Rename меняет только подпись страны или языка. Ключ и id остаются.
func Rename(ctx context.Context, dimension string, id int64, name string) (Entry, error) {
	if dimension != dimCountry && dimension != dimDeviceLang {
		return Entry{}, fmt.Errorf("%w: dimension", domain.ErrValidation)
	}

	if id <= 0 {
		return Entry{}, fmt.Errorf("%w: id", domain.ErrValidation)
	}

	if err := ready(); err != nil {
		return Entry{}, err
	}

	name = strings.TrimSpace(name)

	switch dimension {
	case dimCountry:
		row, err := db.Q.UpdateTargetCountryName(ctx, mapping.UpdateTargetCountryNameParams{ID: id, Name: name})

		if err != nil {
			return Entry{}, db.MapRead(err)
		}

		if row == nil {
			return Entry{}, fmt.Errorf("%w: target dictionary", domain.ErrNotFound)
		}

		publishForget(dimCountry, row.Code)
		return Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)}, nil
	default:
		row, err := db.Q.UpdateTargetDeviceLanguageName(ctx, mapping.UpdateTargetDeviceLanguageNameParams{ID: id, Name: name})

		if err != nil {
			return Entry{}, db.MapRead(err)
		}

		if row == nil {
			return Entry{}, fmt.Errorf("%w: target dictionary", domain.ErrNotFound)
		}

		publishForget(dimDeviceLang, row.Code)
		return Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)}, nil
	}
}

// SetStatus меняет статус строки справочника и сбрасывает её ключ в кеше bid path.
func SetStatus(ctx context.Context, dimension string, id int64, status mapping.StatusType) (Entry, error) {
	if !known(dimension) {
		return Entry{}, fmt.Errorf("%w: dimension", domain.ErrValidation)
	}

	if id <= 0 || !status.Valid() || status == mapping.StatusTypeDeleted {
		return Entry{}, fmt.Errorf("%w: status", domain.ErrValidation)
	}

	if err := ready(); err != nil {
		return Entry{}, err
	}

	switch dimension {
	case dimCountry:
		row, err := db.Q.UpdateTargetCountryStatus(ctx, mapping.UpdateTargetCountryStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimCountry, row.Code)
		return Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)}, nil
	case dimISP:
		row, err := db.Q.UpdateTargetISPStatus(ctx, mapping.UpdateTargetISPStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimISP, placeKey(uintID(row.CountryID), row.Name))
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}, nil
	case dimCarrier:
		row, err := db.Q.UpdateTargetCarrierStatus(ctx, mapping.UpdateTargetCarrierStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimCarrier, placeKey(uintID(row.CountryID), row.Name))
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}, nil
	case dimOS:
		row, err := db.Q.UpdateTargetOperatingSystemStatus(ctx, mapping.UpdateTargetOperatingSystemStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimOS, row.Name)
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}, nil
	case dimOSVersion:
		row, err := db.Q.UpdateTargetOperatingSystemVersionStatus(ctx, mapping.UpdateTargetOperatingSystemVersionStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimOSVersion, placeKey(uint64(row.OsID), row.Version))
		return Entry{ID: row.ID, Version: row.Version, Status: string(row.Status)}, nil
	case dimClient:
		row, err := db.Q.UpdateTargetBrowserStatus(ctx, mapping.UpdateTargetBrowserStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimClient, row.Name)
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}, nil
	case dimClientVersion:
		row, err := db.Q.UpdateTargetBrowserVersionStatus(ctx, mapping.UpdateTargetBrowserVersionStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimClientVersion, placeKey(uint64(row.BrowserID), row.Version))
		return Entry{ID: row.ID, Version: row.Version, Status: string(row.Status)}, nil
	case dimDeviceModel:
		row, err := db.Q.UpdateTargetDeviceModelStatus(ctx, mapping.UpdateTargetDeviceModelStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimDeviceModel, row.Name)
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}, nil
	default:
		row, err := db.Q.UpdateTargetDeviceLanguageStatus(ctx, mapping.UpdateTargetDeviceLanguageStatusParams{ID: id, Status: status})
		if err != nil {
			return Entry{}, db.MapRead(err)
		}
		publishForget(dimDeviceLang, row.Code)
		return Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)}, nil
	}
}

// Remove удаляет строку справочника и снимает её ключ в кеше этого процесса.
// Строка, на которую ссылаются дочерние справочники, остаётся.
func Remove(ctx context.Context, dimension string, id int64) error {
	if !known(dimension) {
		return fmt.Errorf("%w: dimension", domain.ErrValidation)
	}
	if id <= 0 {
		return fmt.Errorf("%w: id", domain.ErrValidation)
	}
	if err := ready(); err != nil {
		return err
	}

	var err error
	switch dimension {
	case dimCountry:
		row, delErr := db.Q.DeleteTargetCountry(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimCountry, row.Code)
		}
	case dimISP:
		row, delErr := db.Q.DeleteTargetISP(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			forgetPlace(dimISP, row.CountryID, row.Name)
		}
	case dimCarrier:
		row, delErr := db.Q.DeleteTargetCarrier(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			forgetPlace(dimCarrier, row.CountryID, row.Name)
		}
	case dimOS:
		row, delErr := db.Q.DeleteTargetOperatingSystem(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimOS, row.Name)
		}
	case dimOSVersion:
		row, delErr := db.Q.DeleteTargetOperatingSystemVersion(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimOSVersion, placeKey(uint64(row.OsID), row.Version))
		}
	case dimClient:
		row, delErr := db.Q.DeleteTargetBrowser(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimClient, row.Name)
		}
	case dimClientVersion:
		row, delErr := db.Q.DeleteTargetBrowserVersion(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimClientVersion, placeKey(uint64(row.BrowserID), row.Version))
		}
	case dimDeviceModel:
		row, delErr := db.Q.DeleteTargetDeviceModel(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimDeviceModel, row.Name)
		}
	default:
		row, delErr := db.Q.DeleteTargetDeviceLanguage(ctx, id)
		err = removed(delErr)
		if err == nil && row != nil {
			publishForget(dimDeviceLang, row.Code)
		}
	}
	return err
}

func removed(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: target dictionary", domain.ErrNotFound)
	}
	mapped := db.MapWrite(err)
	if errors.Is(mapped, domain.ErrReference) {
		return &domain.InUseError{Ref: "строка ещё используется"}
	}
	return mapped
}

// publishForget снимает ключ здесь и просит остальные ноды сделать то же.
// В EntityID измерение и ключ через NUL: кластер пересылает только Entity и EntityID.
func publishForget(dimension, key string) {
	Forget(dimension, key)
	if dimension == "" || key == "" {
		return
	}
	bus.Fanout(kitevent.Message{
		Entity:   domain.EntityTargetDict,
		EntityID: dimension + "\x00" + key,
	})
}

func forgetPlace(dimension string, country pgtype.Int8, name string) {
	publishForget(dimension, placeKey(uintID(country), name))
	if !country.Valid && name == sharedUnknown {
		publishForget(dimension, "shared")
	}
}

func uintID(id pgtype.Int8) uint64 {
	if !id.Valid || id.Int64 <= 0 {
		return 0
	}

	return uint64(id.Int64)
}

func known(dimension string) bool {
	switch dimension {
	case dimCountry, dimISP, dimCarrier, dimOS, dimOSVersion, dimClient, dimDeviceModel, dimDeviceLang, dimClientVersion:
		return true
	default:
		return false
	}
}

func likeQuery(raw string) string {
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(raw))

	for _, r := range raw {
		if r == '\\' || r == '%' || r == '_' {
			b.WriteByte('\\')
		}

		b.WriteRune(r)
	}

	return b.String()
}

func bounds(limit, offset int) (int32, int32) {
	if limit < 0 {
		limit = 0
	}

	if offset < 0 {
		offset = 0
	}

	if limit > math.MaxInt32 {
		limit = math.MaxInt32
	}

	if offset > math.MaxInt32 {
		offset = math.MaxInt32
	}

	return int32(limit), int32(offset)
}

func searchCountries(ctx context.Context, q string, limit, offset int32) ([]Entry, int64, error) {
	total, err := db.Q.CountTargetCountries(ctx, q)

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetCountries(ctx, mapping.SearchTargetCountriesParams{Q: q, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items := make([]Entry, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)})
	}

	return items, total, nil
}

func parentRef(id int64) pgtype.Int8 {
	if id <= 0 {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: id, Valid: true}
}

func searchISPs(ctx context.Context, q string, parent int64, limit, offset int32) ([]Entry, int64, error) {
	ref := parentRef(parent)
	total, err := db.Q.CountTargetISPs(ctx, mapping.CountTargetISPsParams{Q: q, CountryID: ref})

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetISPs(ctx, mapping.SearchTargetISPsParams{Q: q, CountryID: ref, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items, total := named(total, rows, func(row *mapping.SearchTargetISPsRow) Entry {
		return Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)}
	})

	return items, total, nil
}

func searchCarriers(ctx context.Context, q string, parent int64, limit, offset int32) ([]Entry, int64, error) {
	ref := parentRef(parent)
	total, err := db.Q.CountTargetCarriers(ctx, mapping.CountTargetCarriersParams{Q: q, CountryID: ref})

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetCarriers(ctx, mapping.SearchTargetCarriersParams{Q: q, CountryID: ref, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items, total := named(total, rows, func(row *mapping.SearchTargetCarriersRow) Entry {
		return Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)}
	})

	return items, total, nil
}

func searchSystems(ctx context.Context, q string, limit, offset int32) ([]Entry, int64, error) {
	total, err := db.Q.CountTargetOperatingSystems(ctx, q)

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetOperatingSystems(ctx, mapping.SearchTargetOperatingSystemsParams{Q: q, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items, total := named(total, rows, func(row *mapping.TargetOperatingSystem) Entry {
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}
	})

	return items, total, nil
}

func searchBrowsers(ctx context.Context, q string, limit, offset int32) ([]Entry, int64, error) {
	total, err := db.Q.CountTargetBrowsers(ctx, q)

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetBrowsers(ctx, mapping.SearchTargetBrowsersParams{Q: q, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items, total := named(total, rows, func(row *mapping.TargetBrowser) Entry {
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}
	})

	return items, total, nil
}

func searchModels(ctx context.Context, q string, limit, offset int32) ([]Entry, int64, error) {
	total, err := db.Q.CountTargetDeviceModels(ctx, q)

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetDeviceModels(ctx, mapping.SearchTargetDeviceModelsParams{Q: q, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items, total := named(total, rows, func(row *mapping.TargetDeviceModel) Entry {
		return Entry{ID: row.ID, Name: row.Name, Status: string(row.Status)}
	})

	return items, total, nil
}

func searchLanguages(ctx context.Context, q string, limit, offset int32) ([]Entry, int64, error) {
	total, err := db.Q.CountTargetDeviceLanguages(ctx, q)

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetDeviceLanguages(ctx, mapping.SearchTargetDeviceLanguagesParams{Q: q, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items := make([]Entry, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Entry{ID: row.ID, Code: row.Code, Name: row.Name, Status: string(row.Status)})
	}

	return items, total, nil
}

func searchVersions(ctx context.Context, q string, parent int64, limit, offset int32) ([]Entry, int64, error) {
	ref := parentRef(parent)
	total, err := db.Q.CountTargetBrowserVersions(ctx, mapping.CountTargetBrowserVersionsParams{Q: q, BrowserID: ref})

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetBrowserVersions(ctx, mapping.SearchTargetBrowserVersionsParams{Q: q, BrowserID: ref, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items := make([]Entry, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Entry{ID: row.ID, Browser: row.Browser, Version: row.Version, Status: string(row.Status)})
	}

	return items, total, nil
}

func searchOSVersions(ctx context.Context, q string, parent int64, limit, offset int32) ([]Entry, int64, error) {
	ref := parentRef(parent)
	total, err := db.Q.CountTargetOperatingSystemVersions(ctx, mapping.CountTargetOperatingSystemVersionsParams{Q: q, OsID: ref})

	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Q.SearchTargetOperatingSystemVersions(ctx, mapping.SearchTargetOperatingSystemVersionsParams{Q: q, OsID: ref, RowLimit: limit, RowOffset: offset})

	if err != nil {
		return nil, 0, err
	}

	items := make([]Entry, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Entry{ID: row.ID, OS: row.Os, Version: row.Version, Status: string(row.Status)})
	}

	return items, total, nil
}

func named[T any](total int64, rows []*T, entry func(*T) Entry) ([]Entry, int64) {
	items := make([]Entry, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, entry(row))
	}

	return items, total
}
