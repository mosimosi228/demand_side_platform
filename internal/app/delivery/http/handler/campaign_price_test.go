package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPutCampaignPricesRejectsBadRows(t *testing.T) {
	cases := []string{
		`{"rows":[{"site_id":"site-1","price":0}]}`,
		`{"rows":[{"site_id":"  ","price":1}]}`,
		`{"rows":[{"site_id":"site-1","spot_id":"z","price":1},{"site_id":"site-1","spot_id":"z","price":2}]}`,
	}
	for _, body := range cases {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/campaigns/11111111-1111-1111-1111-111111111111/prices", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		PutCampaignPrices(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("body %s code %d %s", body, rr.Code, rr.Body.String())
		}
	}
}
