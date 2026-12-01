package targetdict

import (
	"context"
	"errors"
	"testing"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
)

func TestResolveRejectsEmptyCountry(t *testing.T) {
	_, err := Resolve(context.Background(), bidrequest.Signals{})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("resolve %v", err)
	}
	_, err = Lookup(context.Background(), bidrequest.Signals{})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("lookup %v", err)
	}
}

func TestLikeQuery(t *testing.T) {
	if got := likeQuery(`  100%_a\b  `); got != `100\%\_a\\b` {
		t.Fatalf("pattern %q", got)
	}

	if likeQuery("   ") != "" {
		t.Fatal("blank query")
	}
}

func TestSearchRejectsUnknown(t *testing.T) {
	_, _, err := Search(context.Background(), "region", "", 0, 10, 0)

	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err %v", err)
	}
}

func TestRenameRejectsKey(t *testing.T) {
	_, err := Rename(context.Background(), dimISP, 1, "Rostelecom")

	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err %v", err)
	}
}

func TestRenameRejectsID(t *testing.T) {
	_, err := Rename(context.Background(), dimCountry, 0, "Россия")

	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err %v", err)
	}
}
