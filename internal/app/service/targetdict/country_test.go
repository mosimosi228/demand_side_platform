package targetdict

import (
	"context"
	"errors"
	"testing"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
)

func TestErrNoCountry(t *testing.T) {
	if !errors.Is(ErrNoCountry, domain.ErrValidation) {
		t.Fatal("ErrNoCountry must wrap validation")
	}
	_, err := Lookup(context.Background(), bidrequest.Signals{})
	if !errors.Is(err, ErrNoCountry) {
		t.Fatalf("lookup: %v", err)
	}
	_, err = Resolve(context.Background(), bidrequest.Signals{})
	if !errors.Is(err, ErrNoCountry) {
		t.Fatalf("resolve: %v", err)
	}
}
