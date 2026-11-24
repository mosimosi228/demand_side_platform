package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/nativeassettype/command"
	"ad-network/demand/internal/app/service/nativeassettype/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateNativeAssetType вставляет свой код ассета.
func CreateNativeAssetType(w http.ResponseWriter, r *http.Request) {
	var req request.CreateNativeAssetType
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	auctionID, err := parseUUID(req.AuctionID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		AuctionID: auctionID,
		Code:      req.Code,
		Kind:      mapping.NativeAssetKind(req.Kind),
		Name:      req.Name,
	})
	answer.SendCreated(w, r, row, err)
}

// ListNativeAssetTypes возвращает типы по умолчанию плюс один аукцион, если задан auction_id.
func ListNativeAssetTypes(w http.ResponseWriter, r *http.Request) {
	var req request.ListNativeAssetTypes
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	auctionID := uuid.Nil
	if req.AuctionID != "" {
		id, err := parseUUID(req.AuctionID)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		auctionID = id
	}
	rows, err := query.List(r.Context(), auctionID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, rows)
}

// UpdateNativeAssetType переименовывает код, принадлежащий аукциону.
func UpdateNativeAssetType(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteNativeAssetType
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.UpdateNativeAssetType
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.UpdateInput{ID: id, Name: req.Name})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteNativeAssetType удаляет свой код ассета.
func DeleteNativeAssetType(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteNativeAssetType
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), id))
}
