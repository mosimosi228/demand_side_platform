package handler

import (
	"encoding/json"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction"

	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/http_processor"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// RunAuction читает OpenRTB bid request и пишет OpenRTB bid response.
func RunAuction(w http.ResponseWriter, r *http.Request) {
	var path request.AuctionID

	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}

	var req openrtb2.BidRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		answer.Validation(w, r, err)
		return
	}

	id, err := parseUUID(path.ID)

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	resp, err := auction.Run(r.Context(), id, &req)

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	if resp == nil {
		render.NoContent(w, r)
		return
	}

	render.JSON(w, r, resp)
}

// AskAuction принимает ставку по ссылке /{format}/ask/{id}.
func AskAuction(w http.ResponseWriter, r *http.Request) {
	var path request.AuctionAsk

	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}

	var req openrtb2.BidRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		answer.Validation(w, r, err)
		return
	}

	id, err := parseUUID(path.ID)

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	resp, err := auction.Ask(r.Context(), id, path.Format, &req)

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	if resp == nil {
		render.NoContent(w, r)
		return
	}

	render.JSON(w, r, resp)
}
