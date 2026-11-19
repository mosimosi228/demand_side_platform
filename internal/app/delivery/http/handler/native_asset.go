package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/nativeasset/command"
	"ad-network/demand/internal/app/service/nativeasset/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateNativeAsset inserts an asset.
func CreateNativeAsset(w http.ResponseWriter, r *http.Request) {
	var req request.CreateNativeAsset
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	creativeID, err := parseUUID(req.CreativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	assetTypeID, err := parseUUID(req.AssetTypeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	numberValue, err := numericOf(req.NumberValue)
	if err != nil {
		answer.Err(w, r, errValidation("number_value"))
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		CreativeID:  creativeID,
		AssetTypeID: assetTypeID,
		Kind:        mapping.NativeAssetKind(req.Kind),
		Position:    req.Position,
		Required:    req.Required,
		TextValue:   req.TextValue,
		NumberValue: numberValue,
		ImageURL:    req.ImageURL,
		ImageWidth:  int4Of(req.ImageWidth),
		ImageHeight: int4Of(req.ImageHeight),
		MimeType:    req.MimeType,
		VastURL:     req.VastURL,
	})
	answer.SendCreated(w, r, row, err)
}

// ListNativeAssets returns assets of a creative.
func ListNativeAssets(w http.ResponseWriter, r *http.Request) {
	var req request.ListNativeAssets
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	creativeID, err := parseUUID(req.CreativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	rows, err := query.List(r.Context(), creativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, rows)
}

// UpdateNativeAsset replaces the payload of an asset.
func UpdateNativeAsset(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteNativeAsset
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.CreateNativeAsset
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	numberValue, err := numericOf(req.NumberValue)
	if err != nil {
		answer.Err(w, r, errValidation("number_value"))
		return
	}
	row, err := command.Update(r.Context(), command.UpdateInput{
		ID:          id,
		Position:    req.Position,
		Required:    req.Required,
		TextValue:   req.TextValue,
		NumberValue: numberValue,
		ImageURL:    req.ImageURL,
		ImageWidth:  int4Of(req.ImageWidth),
		ImageHeight: int4Of(req.ImageHeight),
		MimeType:    req.MimeType,
		VastURL:     req.VastURL,
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteNativeAsset removes an asset.
func DeleteNativeAsset(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteNativeAsset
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

func numericOf(raw *string) (pgtype.Numeric, error) {
	if raw == nil || *raw == "" {
		return pgtype.Numeric{}, nil
	}
	var n pgtype.Numeric
	if err := n.Scan(*raw); err != nil {
		return pgtype.Numeric{}, err
	}
	return n, nil
}

func int4Of(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}
