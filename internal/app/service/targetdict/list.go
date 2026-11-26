package targetdict

import (
	"context"

	"ad-network/demand/internal/infra/db"
)

// Item — одна строка справочника для консоли.
type Item struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Lists — строки справочников, которые выбираются в таргетах кампании.
type Lists struct {
	Country       []Item `json:"country"`
	ISP           []Item `json:"isp"`
	Carrier       []Item `json:"carrier"`
	OS            []Item `json:"os"`
	Client        []Item `json:"client"`
	DeviceModel   []Item `json:"device_model"`
	DeviceLang    []Item `json:"device_lang"`
	ClientVersion []Item `json:"client_version"`
	Site          []Item `json:"site"`
}

// List читает справочники из базы для консоли.
func List(ctx context.Context) (Lists, error) {
	if err := ready(); err != nil {
		return Lists{}, err
	}

	var lists Lists
	var err error

	if lists.Country, err = countries(ctx); err != nil {
		return lists, err
	}

	if lists.ISP, err = isps(ctx); err != nil {
		return lists, err
	}

	if lists.Carrier, err = carriers(ctx); err != nil {
		return lists, err
	}

	if lists.OS, err = systems(ctx); err != nil {
		return lists, err
	}

	if lists.Client, err = browsers(ctx); err != nil {
		return lists, err
	}

	if lists.DeviceModel, err = models(ctx); err != nil {
		return lists, err
	}

	if lists.DeviceLang, err = languages(ctx); err != nil {
		return lists, err
	}

	if lists.ClientVersion, err = versions(ctx); err != nil {
		return lists, err
	}

	if lists.Site, err = sites(ctx); err != nil {
		return lists, err
	}

	return lists, nil
}

func countries(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetCountries(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: label(row.Code, row.Name)})
	}

	return items, nil
}

func isps(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetISPs(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Name})
	}

	return items, nil
}

func carriers(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetCarriers(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Name})
	}

	return items, nil
}

func systems(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetOperatingSystems(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Name})
	}

	return items, nil
}

func browsers(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetBrowsers(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Name})
	}

	return items, nil
}

func models(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetDeviceModels(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Name})
	}

	return items, nil
}

func languages(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetDeviceLanguages(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: label(row.Code, row.Name)})
	}

	return items, nil
}

func sites(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetSites(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Value})
	}

	return items, nil
}

func versions(ctx context.Context) ([]Item, error) {
	rows, err := db.Q.ListTargetBrowserVersions(ctx)

	if err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(rows))

	for _, row := range rows {
		if row == nil {
			continue
		}

		items = append(items, Item{ID: row.ID, Name: row.Name})
	}

	return items, nil
}

func label(code, name string) string {
	if name == "" || name == code {
		return code
	}

	return code + " · " + name
}
