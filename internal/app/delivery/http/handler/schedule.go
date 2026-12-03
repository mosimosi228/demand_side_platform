package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaign/query"
	"ad-network/demand/internal/app/service/campaignhours"
	"ad-network/demand/internal/app/service/usersettings"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/mosimosi228/kit/http_processor"
)

type scheduleResponse struct {
	Hours    string `json:"hours"`
	Timezone string `json:"timezone"`
}

type profileResponse struct {
	Timezone string   `json:"timezone"`
	Zones    []string `json:"zones"`
}

// GetCampaignSchedule возвращает маску и пояс владельца.
func GetCampaignSchedule(w http.ResponseWriter, r *http.Request) {
	id, rowOwner, ok := campaignForCaller(w, r)
	if !ok {
		return
	}
	hours := campaignhours.DefaultMask()
	if db.Q != nil {
		row, err := db.Q.GetCampaignHours(r.Context(), id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			answer.Err(w, r, err)
			return
		}
		if err == nil && row != nil && strings.TrimSpace(row.Hours) != "" {
			hours = strings.TrimSpace(row.Hours)
		}
	}
	zone := usersettings.Fallback()
	if rowOwner != nil {
		if name, ok := usersettings.Lookup(*rowOwner); ok {
			zone = name
		}
	}
	answer.JSON(w, r, scheduleResponse{Hours: hours, Timezone: zone})
}

// PutCampaignSchedule сохраняет маску. Статус кампании не меняется.
func PutCampaignSchedule(w http.ResponseWriter, r *http.Request) {
	var req request.CampaignSchedule
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if _, err := domain.ParseHours(strings.TrimSpace(req.Hours)); err != nil {
		answer.Err(w, r, errValidation("hours"))
		return
	}
	id, _, ok := campaignForCaller(w, r)
	if !ok {
		return
	}
	if err := campaignhours.Save(r.Context(), id, strings.TrimSpace(req.Hours)); err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, request.CampaignSchedule{Hours: strings.TrimSpace(req.Hours)})
}

// GetProfile возвращает эффективный пояс и список целых поясов.
func GetProfile(w http.ResponseWriter, r *http.Request) {
	caller, ok := ownerID(w, r)
	if !ok {
		return
	}
	zone := usersettings.Fallback()
	if name, found := usersettings.Lookup(caller); found {
		zone = name
	}
	answer.JSON(w, r, profileResponse{
		Timezone: zone,
		Zones:    domain.WholeHourZones(time.Now().Year()),
	})
}

// PutProfile пишет пояс только человека из токена.
func PutProfile(w http.ResponseWriter, r *http.Request) {
	var req request.Profile
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if !domain.WholeHour(strings.TrimSpace(req.Timezone), time.Now().Year()) {
		answer.Err(w, r, errValidation("timezone"))
		return
	}
	caller, ok := ownerID(w, r)
	if !ok {
		return
	}
	if err := campaignhours.SaveProfile(r.Context(), caller, strings.TrimSpace(req.Timezone)); err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, profileResponse{
		Timezone: strings.TrimSpace(req.Timezone),
		Zones:    domain.WholeHourZones(time.Now().Year()),
	})
}

func campaignForCaller(w http.ResponseWriter, r *http.Request) (uuid.UUID, *uuid.UUID, bool) {
	var path request.DeleteCampaign
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return uuid.Nil, nil, false
	}
	parsed, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return uuid.Nil, nil, false
	}
	seeAll, allowed := permit(w, r, "campaign.see_all")
	if !allowed {
		return uuid.Nil, nil, false
	}
	if seeAll {
		row, err := query.GetAny(r.Context(), parsed)
		if err != nil {
			answer.Err(w, r, err)
			return uuid.Nil, nil, false
		}
		return parsed, row.OwnerID, true
	}
	caller, ok := ownerID(w, r)
	if !ok {
		return uuid.Nil, nil, false
	}
	row, err := query.Get(r.Context(), parsed, caller)
	if err != nil {
		answer.Err(w, r, err)
		return uuid.Nil, nil, false
	}
	return parsed, row.OwnerID, true
}
