package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction/access"
	"ad-network/demand/internal/app/service/auctiontest"
	"github.com/mosimosi228/kit/http_processor"
)

// RunAuctionTest трассирует настоящий выбор аукциона.
// Пустой bid_request собирается из полей. Заполненный JSON идёт как тело запроса.
func RunAuctionTest(w http.ResponseWriter, r *http.Request) {
	var path request.AuctionID
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if _, err := access.Ensure(r.Context(), id); err != nil {
		answer.Err(w, r, err)
		return
	}

	var params auctiontest.Params
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&params); err != nil && err != io.EOF {
		answer.Validation(w, r, err)
		return
	}

	result, err := auctiontest.Run(r.Context(), id, params)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, result)
}
