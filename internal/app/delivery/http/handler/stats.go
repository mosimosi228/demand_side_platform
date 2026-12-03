package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/campaign/query"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/app/service/usersettings"
	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

type statsResponse struct {
	Items []stat.Row `json:"items"`
	Total int        `json:"total"`
}

// GetStats читает дневной rollup. Пустой ClickHouse — items [].
func GetStats(w http.ResponseWriter, r *http.Request) {
	var req request.GetStats
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	group, ok := stat.NormalizeGroup(req.GroupBy)
	if !ok {
		answer.Err(w, r, errValidation("group_by"))
		return
	}
	seeAll, ok := permit(w, r, "campaign.see_all")
	if !ok {
		return
	}
	var owner *uuid.UUID
	if !seeAll {
		caller, ok := ownerID(w, r)
		if !ok {
			return
		}
		owner = &caller
	}
	visible, err := query.ListIDs(r.Context(), owner)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	requested, err := csvUUIDs(req.CampaignID)
	if err != nil {
		answer.Err(w, r, errValidation("campaign_id"))
		return
	}
	ids := stat.Allow(seeAll, requested, visible)
	q, err := statsQuery(req, group)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	q.Since = stat.HourlySince
	q.Zone = reportZone(r, req.Clock, requested)
	reader := stat.Reader(stat.NopReader{})
	if rt := stat.Current(); rt != nil && rt.Read != nil {
		reader = rt.Read
	}
	items := []stat.Row{}
	if len(ids) > 0 {
		items = reader.Aggregate(q, ids)
	}
	if items == nil {
		items = []stat.Row{}
	}
	decorateStats(r.Context(), group, items)
	page, total := pageOf(items, req.Page, req.Limit)
	answer.JSON(w, r, statsResponse{Items: page, Total: total})
}

// StatSnapshot отдаёт снимок этой ноды соседу. Нет — 204.
func StatSnapshot(w http.ResponseWriter, r *http.Request) {
	rt := stat.Current()
	if rt == nil || rt.Look == nil || rt.Look.Local == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	snap, ok := rt.Look.Local.Get(r.URL.Query().Get("id"))
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	answer.JSON(w, r, snap)
}

func reportZone(r *http.Request, clock string, requested []uuid.UUID) string {
	if clock == "owner" && len(requested) == 1 {
		if c, ok := campaignstore.ByID(requested[0]); ok && c.Zone != "" {
			return c.Zone
		}
		return usersettings.Fallback()
	}
	if user, ok := mws.UserFromContext(r.Context()); ok {
		if id, err := uuid.Parse(user.ID); err == nil {
			return usersettings.Name(id)
		}
	}
	return usersettings.Fallback()
}

func statsQuery(req request.GetStats, group string) (stat.Query, error) {
	loc := time.UTC
	if rt := stat.Current(); rt != nil && rt.Loc != nil {
		loc = rt.Loc
	}
	from, err := dayParam(req.From, loc, time.Now().AddDate(0, 0, -6))
	if err != nil {
		return stat.Query{}, errValidation("from")
	}
	to, err := dayParam(req.To, loc, time.Now())
	if err != nil {
		return stat.Query{}, errValidation("to")
	}
	if from.After(to) {
		return stat.Query{}, errValidation("from")
	}
	q := stat.Query{From: from, To: to, GroupBy: group}
	if q.CreativeIDs, err = csvUUIDs(req.CreativeID); err != nil {
		return stat.Query{}, errValidation("creative_id")
	}
	if q.AuctionIDs, err = csvUUIDs(req.AuctionID); err != nil {
		return stat.Query{}, errValidation("auction_id")
	}
	if q.SourceIDs, err = csvUUIDs(req.SourceID); err != nil {
		return stat.Query{}, errValidation("source_id")
	}
	q.SiteIDs = csvParts(req.SiteID)
	if q.CountryIDs, err = csvUint64(req.Country); err != nil {
		return stat.Query{}, errValidation("country")
	}
	if q.OSIDs, err = csvUint64(req.OS); err != nil {
		return stat.Query{}, errValidation("os")
	}
	if q.DeviceModelIDs, err = csvUint64(req.DeviceModel); err != nil {
		return stat.Query{}, errValidation("device_model")
	}
	if q.DeviceLangIDs, err = csvUint64(req.DeviceLang); err != nil {
		return stat.Query{}, errValidation("device_lang")
	}
	if q.ISPIDs, err = csvUint64(req.ISP); err != nil {
		return stat.Query{}, errValidation("isp")
	}
	if q.CarrierIDs, err = csvUint64(req.Carrier); err != nil {
		return stat.Query{}, errValidation("carrier")
	}
	if q.ClientIDs, err = csvUint64(req.Client); err != nil {
		return stat.Query{}, errValidation("client")
	}
	if q.ClientVersionIDs, err = csvUint64(req.ClientVersion); err != nil {
		return stat.Query{}, errValidation("client_version")
	}
	if q.DeviceTypes, err = csvUint8(req.DeviceType); err != nil {
		return stat.Query{}, errValidation("device_type")
	}
	q.IPv6 = csvFlag(req.IPv6)
	q.Mobile = csvFlag(req.Mobile)
	q.Formats = csvPick(req.Format, map[string]struct{}{"in_web": {}, "in_app": {}})
	q.AuctionFormats = csvPick(req.AuctionFormat, map[string]struct{}{"url": {}, "video": {}, "native": {}, "display": {}})
	q.Payments = csvPick(req.Payment, map[string]struct{}{"per_show": {}, "per_click": {}})
	return q, nil
}

func csvParts(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func csvUUIDs(raw string) ([]uuid.UUID, error) {
	parts := csvParts(raw)
	if len(parts) == 0 {
		return nil, nil
	}
	out := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		id, err := uuid.Parse(p)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func csvUint64(raw string) ([]uint64, error) {
	parts := csvParts(raw)
	if len(parts) == 0 {
		return nil, nil
	}
	out := make([]uint64, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func csvUint8(raw string) ([]uint8, error) {
	parts := csvParts(raw)
	if len(parts) == 0 {
		return nil, nil
	}
	out := make([]uint8, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.ParseUint(p, 10, 8)
		if err != nil {
			return nil, err
		}
		out = append(out, uint8(n))
	}
	return out, nil
}

func csvFlag(raw string) *bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true":
		v := true
		return &v
	case "0", "false":
		v := false
		return &v
	default:
		return nil
	}
}

func csvPick(raw string, allow map[string]struct{}) []string {
	parts := csvParts(raw)
	if len(parts) == 0 {
		return nil
	}
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		if _, ok := allow[p]; !ok {
			continue
		}
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

func pageOf(items []stat.Row, page, limit int) ([]stat.Row, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 25
	}
	if limit > 200 {
		limit = 200
	}
	total := len(items)
	start := (page - 1) * limit
	if start >= total {
		return []stat.Row{}, total
	}
	end := start + limit
	if end > total {
		end = total
	}
	return items[start:end], total
}

func dayParam(raw string, loc *time.Location, fallback time.Time) (time.Time, error) {
	if loc == nil {
		loc = time.UTC
	}
	if raw == "" {
		t := fallback.In(loc)
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc), nil
	}
	t, err := time.ParseInLocation("2006-01-02", raw, loc)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

func decorateStats(ctx context.Context, group string, rows []stat.Row) {
	if len(rows) == 0 {
		return
	}
	titles := titlesOf(ctx, group)
	for i := range rows {
		if title, ok := titles[rows[i].GroupKey]; ok {
			rows[i].Title = title
		}
	}
}

func creativeTitle(name, target string) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}
	return target
}

func titlesOf(ctx context.Context, group string) map[string]string {
	out := map[string]string{}
	switch group {
	case "campaign":
		for _, c := range campaignstore.All() {
			out[c.ID.String()] = c.Title
		}
	case "creative":
		for _, c := range campaignstore.All() {
			for _, cr := range c.Display {
				out[cr.ID.String()] = creativeTitle(cr.Name, cr.TargetURL)
			}
			for _, cr := range c.Video {
				out[cr.ID.String()] = creativeTitle(cr.Name, cr.TargetURL)
			}
			for _, cr := range c.Native {
				out[cr.ID.String()] = creativeTitle(cr.Name, cr.TargetURL)
			}
			for _, cr := range c.URL {
				out[cr.ID.String()] = creativeTitle(cr.Name, cr.TargetURL)
			}
		}
	case "source":
		if db.Q == nil {
			return out
		}
		rows, err := db.Q.ListSources(ctx)
		if err != nil {
			return out
		}
		for _, row := range rows {
			if row == nil {
				continue
			}
			title := row.Name
			if title == "" {
				title = row.SourceID
			}
			out[row.ID.String()] = title
		}
	case "country":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetCountries(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "os":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetOperatingSystems(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "isp":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetISPs(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "carrier":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetCarriers(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "device_model":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetDeviceModels(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "device_lang":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetDeviceLanguages(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "client":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetBrowsers(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "client_version":
		fillUint(out, func() ([]idName, error) {
			rows, err := db.Q.ListTargetBrowserVersions(ctx)
			if err != nil {
				return nil, err
			}
			list := make([]idName, 0, len(rows))
			for _, row := range rows {
				if row != nil {
					list = append(list, idName{row.ID, row.Name})
				}
			}
			return list, nil
		})
	case "format":
		out["in_web"] = "In-web"
		out["in_app"] = "In-app"
	case "auction_format":
		out["url"] = "URL"
		out["video"] = "Video"
		out["native"] = "Native"
		out["display"] = "Display"
	case "payment":
		out["per_show"] = "За показ"
		out["per_click"] = "За клик"
	case "device_type":
		out["1"] = "Телефон или планшет"
		out["2"] = "Компьютер"
		out["3"] = "Smart TV"
		out["4"] = "Телефон"
		out["5"] = "Планшет"
		out["6"] = "Подключённое устройство"
		out["7"] = "ТВ-приставка"
	case "is_ipv6":
		out["0"] = "IPv4"
		out["1"] = "IPv6"
	case "is_mobile":
		out["0"] = "Wi‑Fi или провод"
		out["1"] = "Мобильная сеть"
	}
	return out
}

type idName struct {
	ID   int64
	Name string
}

func fillUint(out map[string]string, load func() ([]idName, error)) {
	if db.Q == nil {
		return
	}
	rows, err := load()
	if err != nil {
		return
	}
	for _, row := range rows {
		out[strconv.FormatInt(row.ID, 10)] = row.Name
	}
}
