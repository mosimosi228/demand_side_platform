package auction

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/load"
	"ad-network/demand/internal/app/service/auction/pipeline/dicts"
	"ad-network/demand/internal/app/service/auction/pipeline/display"
	"ad-network/demand/internal/app/service/auction/pipeline/native"
	"ad-network/demand/internal/app/service/auction/pipeline/url"
	"ad-network/demand/internal/app/service/auction/pipeline/video"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/app/service/targetdict"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/ratelimit"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Ask — тот же проход, что Run. Формат в пути должен совпасть с аукционом, иначе адреса нет.
func Ask(ctx context.Context, id uuid.UUID, format string, bidRequest *openrtb2.BidRequest) (*openrtb2.BidResponse, error) {
	row, err := cache.Auction(id, func() (domain.Auction, error) {
		return load.Auction(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	if row.Format.Path() != format {
		return nil, domain.ErrNotFound
	}
	return Run(ctx, id, bidRequest)
}

// Run читает аукцион из кеша, требует статус active и запускает пайплайн формата.
// Пустой ответ — нет ставки.
func Run(ctx context.Context, id uuid.UUID, bidRequest *openrtb2.BidRequest) (*openrtb2.BidResponse, error) {
	if bidRequest == nil || len(bidRequest.Imp) == 0 {
		return nil, fmt.Errorf("%w: imp", domain.ErrValidation)
	}
	if err := bidrequest.RequireInventory(bidRequest); err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
	}

	ctx, err := dicts.Apply(ctx, bidRequest)
	if errors.Is(err, targetdict.ErrNoCountry) {
		if tr := trace.From(ctx); tr != nil {
			tr.Record(trace.Step{
				Code:           "country",
				Title:          "Страна",
				StoppedAuction: true,
				Reason:         "Страна не определена",
			})
		}
		return nil, nil
	}
	if errors.Is(err, domain.ErrNoBid) {
		if tr := trace.From(ctx); tr != nil {
			tr.Record(trace.Step{
				Code:           "target_status",
				Title:          "Статус справочника",
				StoppedAuction: true,
				Reason:         "Значение справочника не активно",
			})
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	auction, err := cache.Auction(id, func() (domain.Auction, error) {
		return load.Auction(ctx, id)
	})

	if err != nil {
		return nil, err
	}

	tr := trace.From(ctx)
	if auction.Status != domain.StatusActive {
		if tr != nil {
			total := len(auction.CampaignBits)
			linked := trace.Contains(auction.CampaignBits, tr.TargetBitID)
			reason := fmt.Sprintf("Аукцион не активен (статус: %s)", trace.StatusLabel(auction.Status))
			tr.DropAll(auction.CampaignBits, reason)
			tr.Record(trace.Step{
				Code:           "auction_status",
				Title:          "Статус аукциона",
				BeforeCount:    total,
				AfterCount:     0,
				DroppedCount:   total,
				TargetIn:       linked,
				TargetOut:      false,
				TargetDropped:  linked,
				StoppedAuction: true,
				Reason:         reason,
			})
		}
		return nil, nil
	}

	if !ratelimit.Allow(auction.ID, auction.RateLimit, auction.RateWindow) {
		return nil, domain.ErrRateLimit
	}

	if auction.FixedPrice && auction.Floor <= 0 {
		if tr != nil {
			total := len(auction.CampaignBits)
			linked := trace.Contains(auction.CampaignBits, tr.TargetBitID)
			reason := "Фиксированная цена равна нулю, ставка не выставляется"
			tr.DropAll(auction.CampaignBits, reason)
			tr.Record(trace.Step{
				Code:           "fixed_zero",
				Title:          "Фиксированная цена",
				BeforeCount:    total,
				AfterCount:     0,
				DroppedCount:   total,
				TargetIn:       linked,
				TargetOut:      false,
				TargetDropped:  linked,
				StoppedAuction: true,
				Reason:         reason,
			})
		}
		return nil, nil
	}

	if tr != nil {
		total := len(auction.CampaignBits)
		linked := trace.Contains(auction.CampaignBits, tr.TargetBitID)
		reason := ""
		if tr.TargetBitID != 0 && !linked {
			reason = "Текущая кампания не привязана к выбранному аукциону"
		}
		tr.Record(trace.Step{
			Code:          "auction_link",
			Title:         "Привязка к аукциону",
			BeforeCount:   total,
			AfterCount:    total,
			DroppedCount:  0,
			TargetIn:      linked,
			TargetOut:     linked,
			TargetDropped: tr.TargetBitID != 0 && !linked,
			Reason:        reason,
		})
	}

	var resp *openrtb2.BidResponse
	switch auction.Format {
	case domain.FormatURL:
		resp, err = url.Run(ctx, auction, bidRequest)
	case domain.FormatVideo:
		if bidRequest.Imp[0].Video == nil {
			if tr != nil {
				recordMissingImpFormat(tr, auction, "imp[0].video")
			}
			return nil, nil
		}
		resp, err = video.Run(ctx, auction, bidRequest)
	case domain.FormatNative:
		if bidRequest.Imp[0].Native == nil {
			if tr != nil {
				recordMissingImpFormat(tr, auction, "imp[0].native")
			}
			return nil, nil
		}
		resp, err = native.Run(ctx, auction, bidRequest)
	case domain.FormatDisplay:
		if bidRequest.Imp[0].Banner == nil {
			if tr != nil {
				recordMissingImpFormat(tr, auction, "imp[0].banner")
			}
			return nil, nil
		}
		resp, err = display.Run(ctx, auction, bidRequest)
	default:
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	stat.OnBid(ctx, auction, bidRequest, resp)
	return resp, nil
}

func recordMissingImpFormat(tr *trace.Collector, auction domain.Auction, field string) {
	total := len(auction.CampaignBits)
	linked := trace.Contains(auction.CampaignBits, tr.TargetBitID)
	reason := fmt.Sprintf("В OpenRTB-запросе отсутствует объект %s для формата аукциона", field)
	tr.DropAll(auction.CampaignBits, reason)
	tr.Record(trace.Step{
		Code:           "imp_format",
		Title:          "Формат запроса OpenRTB",
		BeforeCount:    total,
		AfterCount:     0,
		DroppedCount:   total,
		TargetIn:       linked,
		TargetOut:      false,
		TargetDropped:  linked,
		StoppedAuction: true,
		Reason:         reason,
	})
}
