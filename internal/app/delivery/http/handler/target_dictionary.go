package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/targetdict"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/http_processor"
)

// ListTargetDictionaries возвращает страницу справочника.
func ListTargetDictionaries(w http.ResponseWriter, r *http.Request) {
	var req request.ListTargetDictionaries
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}

	parent, _ := strconv.ParseInt(req.Parent, 10, 64)
	rows, total, err := targetdict.Search(r.Context(), req.Dimension, req.Q, parent, mws.Limit(r.Context()), mws.Offset(r.Context()))

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	answer.Page(w, r, rows, mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// UpdateTargetDictionaryName пишет подпись страны или языка.
func UpdateTargetDictionaryName(w http.ResponseWriter, r *http.Request) {
	var path request.TargetDictionaryItem
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}

	var body request.UpdateTargetDictionaryName
	if err := http_processor.GetSafeJsonBody(&body)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}

	id, err := dictionaryID(path.ID)

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	labeled := path.Dimension == "country" || path.Dimension == "device_lang"
	if body.Status == "" && !labeled {
		answer.Err(w, r, fmt.Errorf("%w: status", domain.ErrValidation))
		return
	}

	var row any
	if labeled {
		row, err = targetdict.Rename(r.Context(), path.Dimension, id, body.Name)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
	}
	if body.Status != "" {
		row, err = targetdict.SetStatus(r.Context(), path.Dimension, id, mapping.StatusType(body.Status))
		if err != nil {
			answer.Err(w, r, err)
			return
		}
	}

	answer.JSON(w, r, row)
}

// DeleteTargetDictionary удаляет строку справочника.
func DeleteTargetDictionary(w http.ResponseWriter, r *http.Request) {
	var path request.TargetDictionaryItem
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}

	id, err := dictionaryID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}

	answer.Removed(w, r, targetdict.Remove(r.Context(), path.Dimension, id))
}

func dictionaryID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)

	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: id", domain.ErrValidation)
	}

	return id, nil
}
