package outbox

import (
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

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
