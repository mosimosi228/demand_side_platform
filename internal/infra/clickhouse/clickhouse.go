package clickhouse

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/domain"
	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	migrate "github.com/golang-migrate/migrate/v4"
	mch "github.com/golang-migrate/migrate/v4/database/clickhouse"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// DB — склад статы. Пустой dsn даёт no-op Insert и пустой Aggregate.
type DB struct {
	conn driver.Conn
}

// Open подключается и гоняет миграции. Пустой dsn — без ClickHouse.
func Open(ctx context.Context, dsn string) (*DB, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return &DB{}, nil
	}
	opts, err := ch.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("clickhouse dsn: %w", err)
	}
	if opts.Auth.Database == "" {
		opts.Auth.Database = "default"
	}
	if err := migrateUp(opts); err != nil {
		return nil, err
	}
	conn, err := ch.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("clickhouse open: %w", err)
	}
	if err := conn.Ping(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("clickhouse ping: %w", err)
	}
	return &DB{conn: conn}, nil
}

// Close закрывает native-соединение.
func (d *DB) Close() {
	if d == nil || d.conn == nil {
		return
	}
	_ = d.conn.Close()
	d.conn = nil
}

func migrateUp(opts *ch.Options) error {
	source, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return err
	}
	copyOpts := *opts
	if copyOpts.Settings == nil {
		copyOpts.Settings = ch.Settings{}
	}
	sqlDB := ch.OpenDB(&copyOpts)
	driverInst, err := mch.WithInstance(sqlDB, &mch.Config{
		MigrationsTable:       "schema_migrations",
		DatabaseName:          copyOpts.Auth.Database,
		MultiStatementEnabled: true,
	})
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("clickhouse migrate driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "clickhouse", driverInst)
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("clickhouse migrate: %w", err)
	}
	defer func() { _, _ = m.Close(); _ = sqlDB.Close() }()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("clickhouse migrate up: %w", err)
	}
	v, dirty, _ := m.Version()
	slog.Info("clickhouse migrations applied", slog.Uint64("version", uint64(v)), slog.Bool("dirty", dirty))
	return nil
}

var insertSQL = `INSERT INTO stat_event (
	event_date, event_type, user_id,
	campaign_id, creative_id, auction_id, source_id,
	site_id, country_id, os_id, device_model_id, device_lang_id,
	isp_id, carrier_id, client_id, client_version_id,
	device_type, is_ipv6, is_mobile,
	format, auction_format, payment, spend_micros, event_time
)`

// Insert пишет батч в stat_event. Без соединения — no-op.
func (d *DB) Insert(batch []stat.Event) {
	if d == nil || d.conn == nil || len(batch) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	prep, err := d.conn.PrepareBatch(ctx, insertSQL)
	if err != nil {
		slog.Error("stat insert prepare", slog.Any("err", err))
		return
	}
	for _, e := range batch {
		kind, ok := kindName(e.Kind)
		if !ok {
			continue
		}
		if err := prep.Append(
			e.Day,
			kind,
			e.UserID,
			e.CampaignID,
			e.CreativeID,
			e.AuctionID,
			e.SourceID,
			e.SiteID,
			e.CountryID,
			e.OSID,
			e.DeviceModelID,
			e.DeviceLangID,
			e.ISPID,
			e.CarrierID,
			e.ClientID,
			e.ClientVersionID,
			e.DeviceType,
			boolU8(e.IPv6),
			boolU8(e.Mobile),
			formatName(e.Format),
			auctionFormatName(e.AuctionFormat),
			paymentName(e.Payment),
			e.SpendMicros,
			eventAt(e.EventAt),
		); err != nil {
			slog.Error("stat insert row", slog.Any("err", err))
			return
		}
	}
	if err := prep.Send(); err != nil {
		slog.Error("stat insert send", slog.Any("err", err))
	}
}

func eventAt(t time.Time) time.Time {
	if t.IsZero() {
		return time.Unix(0, 0).UTC()
	}
	return t.UTC()
}

// Aggregate читает stat_daily или stat_hour. Нет CH или нет кампаний — [].
func (d *DB) Aggregate(q stat.Query, campaignIDs []uuid.UUID) []stat.Row {
	if d == nil || d.conn == nil || len(campaignIDs) == 0 {
		return []stat.Row{}
	}
	if stat.SourceTable(q.GroupBy, q.From, q.Since) == "stat_hour" {
		return d.aggregateHour(q, campaignIDs)
	}
	group, ok := groupExpr(q.GroupBy)
	if !ok {
		return []stat.Row{}
	}
	where, args := filterWhere(q, campaignIDs)
	sqlText := fmt.Sprintf(`
SELECT %s AS group_key,
	sum(bids) AS bids,
	sum(nurls) AS nurls,
	sum(impressions) AS impressions,
	sum(clicks) AS clicks,
	sum(spend_micros) AS spend_micros
FROM stat_daily
WHERE %s
GROUP BY group_key
ORDER BY group_key`, group, where)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rows, err := d.conn.Query(ctx, sqlText, args...)
	if err != nil {
		slog.Error("stat aggregate", slog.Any("err", err))
		return []stat.Row{}
	}
	defer rows.Close()
	out := []stat.Row{}
	for rows.Next() {
		var row stat.Row
		if err := rows.Scan(&row.GroupKey, &row.Bids, &row.Nurls, &row.Impressions, &row.Clicks, &row.SpendMicros); err != nil {
			slog.Error("stat aggregate scan", slog.Any("err", err))
			return []stat.Row{}
		}
		out = append(out, row)
	}
	return out
}

func (d *DB) aggregateHour(q stat.Query, campaignIDs []uuid.UUID) []stat.Row {
	zone := q.Zone
	if zone == "" || !domain.WholeHour(zone, time.Now().Year()) {
		zone = "UTC"
	}
	expr := "formatDateTime(toTimeZone(hour_utc, ?), '%Y-%m-%d')"
	if q.GroupBy == "hour" {
		expr = "formatDateTime(toTimeZone(hour_utc, ?), '" + stat.HourGroupFormat + "')"
	} else if q.GroupBy != "date" {
		return []stat.Row{}
	}
	where, args := hourWhere(q, campaignIDs, zone)
	sqlText := fmt.Sprintf(`
SELECT %s AS group_key,
	sum(bids) AS bids,
	sum(nurls) AS nurls,
	sum(impressions) AS impressions,
	sum(clicks) AS clicks,
	sum(spend_micros) AS spend_micros
FROM stat_hour
WHERE %s
GROUP BY group_key
ORDER BY group_key`, expr, where)
	args = append([]any{zone}, args...)
	return d.queryRows(sqlText, args)
}

func (d *DB) queryRows(sqlText string, args []any) []stat.Row {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rows, err := d.conn.Query(ctx, sqlText, args...)
	if err != nil {
		slog.Error("stat aggregate", slog.Any("err", err))
		return []stat.Row{}
	}
	defer rows.Close()
	out := []stat.Row{}
	for rows.Next() {
		var row stat.Row
		if err := rows.Scan(&row.GroupKey, &row.Bids, &row.Nurls, &row.Impressions, &row.Clicks, &row.SpendMicros); err != nil {
			slog.Error("stat aggregate scan", slog.Any("err", err))
			return []stat.Row{}
		}
		out = append(out, row)
	}
	return out
}

func hourWhere(q stat.Query, campaignIDs []uuid.UUID, zone string) (string, []any) {
	q.From = time.Date(q.From.Year(), q.From.Month(), q.From.Day(), 0, 0, 0, 0, time.UTC)
	q.To = time.Date(q.To.Year(), q.To.Month(), q.To.Day(), 0, 0, 0, 0, time.UTC)
	cond := []string{
		"toDate(toTimeZone(hour_utc, ?)) >= ?",
		"toDate(toTimeZone(hour_utc, ?)) <= ?",
		"campaign_id IN ?",
	}
	args := []any{zone, q.From, zone, q.To, campaignIDs}
	where, rest := filterTail(q)
	if where != "" {
		cond = append(cond, where)
		args = append(args, rest...)
	}
	return strings.Join(cond, " AND "), args
}

func groupExpr(groupBy string) (string, bool) {
	name, ok := stat.NormalizeGroup(groupBy)
	if !ok {
		return "", false
	}
	switch name {
	case "date":
		return "toString(event_date)", true
	case "campaign":
		return "toString(campaign_id)", true
	case "creative":
		return "toString(creative_id)", true
	case "auction":
		return "toString(auction_id)", true
	case "source":
		return "toString(source_id)", true
	case "site":
		return "toString(site_id)", true
	case "country":
		return "toString(country_id)", true
	case "os":
		return "toString(os_id)", true
	case "device_model":
		return "toString(device_model_id)", true
	case "device_lang":
		return "toString(device_lang_id)", true
	case "isp":
		return "toString(isp_id)", true
	case "carrier":
		return "toString(carrier_id)", true
	case "client":
		return "toString(client_id)", true
	case "client_version":
		return "toString(client_version_id)", true
	case "format":
		return "toString(format)", true
	case "auction_format":
		return "toString(auction_format)", true
	case "payment":
		return "toString(payment)", true
	case "device_type":
		return "toString(device_type)", true
	case "is_ipv6":
		return "toString(is_ipv6)", true
	case "is_mobile":
		return "toString(is_mobile)", true
	default:
		return "", false
	}
}

func filterWhere(q stat.Query, campaignIDs []uuid.UUID) (string, []any) {
	cond := []string{"event_date >= ?", "event_date <= ?", "campaign_id IN ?"}
	args := []any{q.From, q.To, campaignIDs}
	tail, rest := filterTail(q)
	if tail != "" {
		cond = append(cond, tail)
		args = append(args, rest...)
	}
	return strings.Join(cond, " AND "), args
}

func filterTail(q stat.Query) (string, []any) {
	var cond []string
	var args []any
	addUUID := func(col string, ids []uuid.UUID) {
		if len(ids) == 0 {
			return
		}
		cond = append(cond, col+" IN ?")
		args = append(args, ids)
	}
	addUint := func(col string, ids []uint64) {
		if len(ids) == 0 {
			return
		}
		cond = append(cond, col+" IN ?")
		args = append(args, ids)
	}
	addStr := func(col string, vals []string) {
		if len(vals) == 0 {
			return
		}
		cond = append(cond, col+" IN ?")
		args = append(args, vals)
	}
	addUUID("creative_id", q.CreativeIDs)
	addUUID("auction_id", q.AuctionIDs)
	addUUID("source_id", q.SourceIDs)
	addStr("site_id", q.SiteIDs)
	addUint("country_id", q.CountryIDs)
	addUint("os_id", q.OSIDs)
	addUint("device_model_id", q.DeviceModelIDs)
	addUint("device_lang_id", q.DeviceLangIDs)
	addUint("isp_id", q.ISPIDs)
	addUint("carrier_id", q.CarrierIDs)
	addUint("client_id", q.ClientIDs)
	addUint("client_version_id", q.ClientVersionIDs)
	if len(q.DeviceTypes) > 0 {
		cond = append(cond, "device_type IN ?")
		args = append(args, q.DeviceTypes)
	}
	if q.IPv6 != nil {
		cond = append(cond, "is_ipv6 = ?")
		args = append(args, boolU8(*q.IPv6))
	}
	if q.Mobile != nil {
		cond = append(cond, "is_mobile = ?")
		args = append(args, boolU8(*q.Mobile))
	}
	addStr("format", q.Formats)
	addStr("auction_format", q.AuctionFormats)
	addStr("payment", q.Payments)
	return strings.Join(cond, " AND "), args
}

// CreativeCount — сумма показов и кликов одного креатива в stat_daily.
type CreativeCount struct {
	Impressions uint64
	Clicks      uint64
}

// CreativeTotals читает суммы по creative_id. Нет соединения — live false, без ошибки.
func (d *DB) CreativeTotals(ctx context.Context) (map[uuid.UUID]CreativeCount, bool, error) {
	if d == nil || d.conn == nil {
		return nil, false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	rows, err := d.conn.Query(ctx, `
SELECT creative_id,
	sum(impressions) AS impressions,
	sum(clicks) AS clicks
FROM stat_daily
GROUP BY creative_id`)
	if err != nil {
		return nil, true, err
	}
	defer rows.Close()
	out := map[uuid.UUID]CreativeCount{}
	for rows.Next() {
		var id uuid.UUID
		var impressions, clicks uint64
		if err := rows.Scan(&id, &impressions, &clicks); err != nil {
			return nil, true, err
		}
		out[id] = CreativeCount{Impressions: impressions, Clicks: clicks}
	}
	if err := rows.Err(); err != nil {
		return nil, true, err
	}
	return out, true, nil
}

func kindName(k stat.Kind) (string, bool) {
	switch k {
	case stat.KindBid, stat.KindNurl, stat.KindShow, stat.KindClick:
		return string(k), true
	default:
		return "", false
	}
}

func formatName(f stat.Format) string {
	if f == stat.FormatInApp {
		return "in_app"
	}
	return "in_web"
}

func auctionFormatName(f domain.Format) string {
	switch f {
	case domain.FormatVideo:
		return "video"
	case domain.FormatNative:
		return "native"
	case domain.FormatDisplay:
		return "display"
	default:
		return "url"
	}
}

func paymentName(p domain.Payment) string {
	if p == domain.PaymentPerClick {
		return "per_click"
	}
	return "per_show"
}

func boolU8(v bool) uint8 {
	if v {
		return 1
	}
	return 0
}
