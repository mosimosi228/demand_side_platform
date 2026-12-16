package outbox

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

func seenFiles(t *testing.T, dir string) []string {
	t.Helper()
	all, err := filepath.Glob(filepath.Join(dir, "seen-*.log"))
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestSeenKeys24HoursThenRotate(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	log, err := OpenAt(dir, clock)
	if err != nil {
		t.Fatal(err)
	}
	rec := Record{Bid: "b1", Kind: "show", User: uuid.New(), Campaign: uuid.New(), Micros: 1}
	if ok, err := log.Append(rec); err != nil || !ok {
		t.Fatalf("append %v %v", ok, err)
	}
	if err = log.Ack(map[uint64]struct{}{log.Pending()[0].Seq: {}}); err != nil {
		t.Fatal(err)
	}

	now = now.Add(24 * time.Hour)
	if ok, err := log.Append(rec); err != nil || ok {
		t.Fatalf("repeat inside 24h charged %v %v", ok, err)
	}
	if err = log.Sync(); err != nil {
		t.Fatal(err)
	}
	if err = log.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := OpenAt(dir, clock)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := again.Append(rec); err != nil || ok {
		t.Fatalf("repeat after restart inside 24h charged %v %v", ok, err)
	}

	now = now.Add(time.Hour)
	if err = again.Sync(); err != nil {
		t.Fatal(err)
	}
	for _, file := range seenFiles(t, dir) {
		if filepath.Base(file) == "seen-2026121610.log" {
			t.Fatalf("old file left %v", file)
		}
	}
	if ok, err := again.Append(rec); err != nil || !ok {
		t.Fatalf("key older than window still kept %v %v", ok, err)
	}
	if err = again.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSeenKeepsPendingKeyPastWindow(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	log, err := OpenAt(dir, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	rec := Record{Bid: "b1", Kind: "show", User: uuid.New(), Campaign: uuid.New(), Micros: 1}
	if _, err = log.Append(rec); err != nil {
		t.Fatal(err)
	}
	now = now.Add(48 * time.Hour)
	if err = log.Sync(); err != nil {
		t.Fatal(err)
	}
	if ok, err := log.Append(rec); err != nil || ok {
		t.Fatalf("pending key dropped %v %v", ok, err)
	}
}

func TestLegacySeenMovesToCurrentHour(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "seen.log"), []byte("b1\tshow\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	log, err := OpenAt(dir, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	if _, err = os.Stat(filepath.Join(dir, "seen.log")); !os.IsNotExist(err) {
		t.Fatalf("legacy left %v", err)
	}
	if files := seenFiles(t, dir); len(files) != 1 || filepath.Base(files[0]) != "seen-2026121610.log" {
		t.Fatalf("files %v", files)
	}
	ok, err := log.Append(Record{Bid: "b1", Kind: "show", User: uuid.New(), Campaign: uuid.New(), Micros: 1})
	if err != nil || ok {
		t.Fatalf("legacy key lost %v %v", ok, err)
	}
}

func TestAppendDuplicateAndRestart(t *testing.T) {
	dir := t.TempDir()
	log, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	user := uuid.New()
	camp := uuid.New()
	ok, err := log.Append(Record{Bid: "b1", Kind: "show", User: user, Campaign: camp, Micros: 3000})
	if err != nil || !ok {
		t.Fatalf("append %v %v", ok, err)
	}
	ok, err = log.Append(Record{Bid: "b1", Kind: "show", User: user, Campaign: camp, Micros: 3000})
	if err != nil || ok {
		t.Fatalf("dup %v %v", ok, err)
	}
	if err = log.Sync(); err != nil {
		t.Fatal(err)
	}
	if err = log.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	rows := again.Pending()
	if len(rows) != 1 || rows[0].Micros != 3000 || rows[0].User != user || rows[0].Campaign != camp {
		t.Fatalf("%+v", rows)
	}
	ok, err = again.Append(Record{Bid: "b1", Kind: "show", User: user, Campaign: camp, Micros: 3000})
	if err != nil || ok {
		t.Fatalf("dup after restart %v %v", ok, err)
	}
}

func TestSyncKeepsFlushedRecord(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "box")
	log, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = log.Append(Record{Bid: "a", Kind: "click", User: uuid.New(), Campaign: uuid.New(), Micros: 10}); err != nil {
		t.Fatal(err)
	}
	if err = log.Sync(); err != nil {
		t.Fatal(err)
	}
	if _, err = log.Append(Record{Bid: "b", Kind: "click", User: uuid.New(), Campaign: uuid.New(), Micros: 20}); err != nil {
		t.Fatal(err)
	}
	if err = log.Sync(); err != nil {
		t.Fatal(err)
	}
	if err = log.Close(); err != nil {
		t.Fatal(err)
	}
	again, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	rows := again.Pending()
	if len(rows) != 2 || rows[0].Bid != "a" || rows[1].Bid != "b" {
		t.Fatalf("%+v", rows)
	}
}

func TestAckDropsPendingKeepsIdempotency(t *testing.T) {
	dir := t.TempDir()
	log, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = log.Append(Record{Bid: "a", Kind: "show", User: uuid.New(), Campaign: uuid.New(), Micros: 1}); err != nil {
		t.Fatal(err)
	}
	rows := log.Pending()
	if err = log.Ack(map[uint64]struct{}{rows[0].Seq: {}}); err != nil {
		t.Fatal(err)
	}
	if len(log.Pending()) != 0 {
		t.Fatal("pending left")
	}
	ok, err := log.Append(Record{Bid: "a", Kind: "show", User: uuid.New(), Campaign: uuid.New(), Micros: 1})
	if err != nil || ok {
		t.Fatalf("acked bid charged again %v %v", ok, err)
	}
	if err = log.Close(); err != nil {
		t.Fatal(err)
	}
}
