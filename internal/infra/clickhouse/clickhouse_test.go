package clickhouse

import (
	"context"
	"strings"
	"testing"
	"time"

	"ad-network/demand/internal/app/service/stat"
	"github.com/google/uuid"
)

func TestDailySQLOmitsUserID(t *testing.T) {
	raw, err := migrationsFS.ReadFile("migrations/0001_stat.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	i := strings.Index(s, "CREATE TABLE IF NOT EXISTS stat_daily")
	if i < 0 {
		t.Fatal("stat_daily")
	}
	j := strings.Index(s[i:], "CREATE MATERIALIZED VIEW")
	if j < 0 {
		t.Fatal("mv")
	}
	daily := s[i : i+j]
	if strings.Contains(daily, "user_id") {
		t.Fatal("user_id in stat_daily")
	}
	if !strings.Contains(daily, "ORDER BY") {
		t.Fatal("order")
	}
	mv := s[strings.Index(s, "CREATE MATERIALIZED VIEW"):]
	if strings.Contains(mv, "user_id") {
		t.Fatal("user_id in mv")
	}
	if strings.Contains(strings.ToUpper(mv), "EVENT_TYPE") && strings.Contains(mv, "GROUP BY") {
		group := mv[strings.LastIndex(mv, "GROUP BY"):]
		if strings.Contains(group, "event_type") {
			t.Fatal("event_type in daily group")
		}
	}
}

func TestHourSQLOmitsUserID(t *testing.T) {
	raw, err := migrationsFS.ReadFile("migrations/0003_stat_hour.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if strings.Contains(s, "user_id") {
		t.Fatal("user_id in stat_hour")
	}
	if !strings.Contains(s, "hour_utc") || !strings.Contains(s, "event_time") {
		t.Fatal("hour columns")
	}
}

func TestOpenEmptyDSN(t *testing.T) {
	db, err := Open(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if db == nil {
		t.Fatal("nil")
	}
	db.Insert([]stat.Event{{Kind: stat.KindBid}})
	rows := db.Aggregate(stat.Query{}, nil)
	if rows == nil || len(rows) != 0 {
		t.Fatalf("%v", rows)
	}
	db.Close()
}

func TestFilterWhereDims(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	where, args := filterWhere(stat.Query{
		From:       time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		To:         time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
		CountryIDs: []uint64{7},
		Formats:    []string{"in_web"},
	}, []uuid.UUID{id})
	if !strings.Contains(where, "country_id IN ?") || !strings.Contains(where, "format IN ?") {
		t.Fatal(where)
	}
	if !strings.Contains(where, "campaign_id IN ?") {
		t.Fatal(where)
	}
	if len(args) != 5 {
		t.Fatalf("args %d", len(args))
	}
}

func TestEventInsertOmitsAdvertise(t *testing.T) {
	if strings.Contains(strings.ToLower(insertSQL), "advertise") {
		t.Fatal(insertSQL)
	}
}

func TestGroupExprFormat(t *testing.T) {
	expr, ok := groupExpr("format")
	if !ok || expr != "toString(format)" {
		t.Fatalf("%s %v", expr, ok)
	}
	if _, ok := groupExpr("user_id"); ok {
		t.Fatal("user_id")
	}
}
