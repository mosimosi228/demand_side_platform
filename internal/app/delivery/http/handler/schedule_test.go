package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ad-network/demand/internal/app/delivery/http/request"
)

func TestPutScheduleRejectsBadHours(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/api/v1/campaigns/x/schedule", bytes.NewBufferString(`{"hours":"abc"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	PutCampaignSchedule(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "moderated") {
		t.Fatal("status changed")
	}
}

func TestPutProfileRejectsFractionalZone(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/api/v1/profile", bytes.NewBufferString(`{"timezone":"Asia/Kolkata","user_id":"11111111-1111-1111-1111-111111111111"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	PutProfile(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
}

func TestProfileBodyIgnoresForeignID(t *testing.T) {
	var req request.Profile
	if err := json.Unmarshal([]byte(`{"user_id":"11111111-1111-1111-1111-111111111111","timezone":"Europe/Moscow"}`), &req); err != nil {
		t.Fatal(err)
	}
	if req.Timezone != "Europe/Moscow" {
		t.Fatal(req.Timezone)
	}
}
