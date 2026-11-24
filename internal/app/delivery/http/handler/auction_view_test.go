package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"ad-network/demand/internal/app/delivery/http/mws"
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

func TestViewAuctionHidesExternalID(t *testing.T) {
	ext := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	row := &mapping.Auction{ID: uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"), ExternalID: &ext}

	raw, err := json.Marshal(viewAuction(userRequest("user"), row))
	if err != nil {
		t.Fatal(err)
	}
	var user map[string]any
	if err := json.Unmarshal(raw, &user); err != nil {
		t.Fatal(err)
	}
	if _, ok := user["external_id"]; ok {
		t.Fatalf("user saw external_id: %s", raw)
	}

	raw, err = json.Marshal(viewAuction(userRequest("admin"), row))
	if err != nil {
		t.Fatal(err)
	}
	var admin map[string]any
	if err := json.Unmarshal(raw, &admin); err != nil {
		t.Fatal(err)
	}
	if admin["external_id"] != ext.String() {
		t.Fatalf("admin missing external_id: %s", raw)
	}
}

func userRequest(role string) *http.Request {
	r, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		panic(err)
	}
	return r.WithContext(context.WithValue(r.Context(), mws.UserCtxParam, &mws.User{Role: role}))
}
