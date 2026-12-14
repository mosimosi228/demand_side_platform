package campaignstore

import (
	"context"
	"log/slog"
	"math/big"
	"strings"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/media"
	"ad-network/demand/internal/app/service/usersettings"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Reload читает все кампании, креативы, настройки, ассеты, трекеры и лимиты из БД
// в доменные DTO, один раз проиндексированные по bit_id, чтобы bid path не ходил в БД.
func Reload(ctx context.Context) error {
	if db.Q == nil {
		Replace(nil)
		return nil
	}

	campaigns, err := db.Q.ListAllCampaigns(ctx)
	if err != nil {
		return err
	}
	creatives, err := db.Q.ListAllCreatives(ctx)
	if err != nil {
		return err
	}
	urlRows, err := db.Q.ListAllURLCreativeSettings(ctx)
	if err != nil {
		return err
	}
	videoRows, err := db.Q.ListAllVideoCreativeSettings(ctx)
	if err != nil {
		return err
	}
	displayRows, err := db.Q.ListAllDisplayCreativeSettings(ctx)
	if err != nil {
		return err
	}
	nativeRows, err := db.Q.ListAllNativeCreativeSettings(ctx)
	if err != nil {
		return err
	}
	assetRows, err := db.Q.ListAllNativeCreativeAssets(ctx)
	if err != nil {
		return err
	}
	trackerRows, err := db.Q.ListAllNativeCreativeEventtrackers(ctx)
	if err != nil {
		return err
	}
	limitRows, err := db.Q.ListAllCampaignLimits(ctx)
	if err != nil {
		return err
	}
	if err := usersettings.Reload(ctx); err != nil {
		return err
	}
	hourRows, err := db.Q.ListCampaignHours(ctx)
	if err != nil {
		return err
	}

	urlByCreative := make(map[uuid.UUID]*mapping.UrlCreativeSetting, len(urlRows))
	for _, r := range urlRows {
		if r != nil {
			urlByCreative[r.CreativeID] = r
		}
	}
	videoByCreative := make(map[uuid.UUID]*mapping.VideoCreativeSetting, len(videoRows))
	for _, r := range videoRows {
		if r != nil {
			videoByCreative[r.CreativeID] = r
		}
	}
	displayByCreative := make(map[uuid.UUID]*mapping.DisplayCreativeSetting, len(displayRows))
	for _, r := range displayRows {
		if r != nil {
			displayByCreative[r.CreativeID] = r
		}
	}
	nativeByCreative := make(map[uuid.UUID]*mapping.NativeCreativeSetting, len(nativeRows))
	for _, r := range nativeRows {
		if r != nil {
			nativeByCreative[r.CreativeID] = r
		}
	}
	assetsByCreative := make(map[uuid.UUID][]domain.NativeAsset, len(nativeRows))
	brokenMedia := map[uuid.UUID]struct{}{}
	for _, a := range assetRows {
		if a == nil {
			continue
		}
		imageURL, okImage := resolveOrSkip(strVal(a.ImageUrl))
		vastURL, okVast := resolveOrSkip(strVal(a.VastUrl))
		if !okImage || !okVast {
			brokenMedia[a.CreativeID] = struct{}{}
			continue
		}
		assetsByCreative[a.CreativeID] = append(assetsByCreative[a.CreativeID], domain.NativeAsset{
			Code:     a.AssetCode,
			Kind:     nativeKindOf(a.Kind),
			Position: a.Position,
			Required: a.Required,
			Text:     strVal(a.TextValue),
			Number:   numericVal(a.NumberValue),
			ImageURL: imageURL,
			Width:    int4Val(a.ImageWidth),
			Height:   int4Val(a.ImageHeight),
			Mime:     strVal(a.MimeType),
			VastURL:  vastURL,
		})
	}
	trackersByCreative := make(map[uuid.UUID][]domain.NativeTracker, len(nativeRows))
	for _, t := range trackerRows {
		if t == nil {
			continue
		}
		trackersByCreative[t.CreativeID] = append(trackersByCreative[t.CreativeID], domain.NativeTracker{
			Event:  t.Event,
			Method: t.Method,
			URL:    t.Url,
		})
	}
	limitsByCampaign := make(map[uuid.UUID]domain.Limits, len(campaigns))
	for _, l := range limitRows {
		if l == nil {
			continue
		}
		lim := limitsByCampaign[l.CampaignID]
		switch l.LimitType {
		case mapping.LimitTypeMoneyDay:
			lim.MoneyDay = l.LimitValue
			lim.Set |= domain.LimitMoneyDay
		case mapping.LimitTypeShowDay:
			lim.ShowDay = l.LimitValue
			lim.Set |= domain.LimitShowDay
		case mapping.LimitTypeClickDay:
			lim.ClickDay = l.LimitValue
			lim.Set |= domain.LimitClickDay
		case mapping.LimitTypeMoneyAll:
			lim.MoneyAll = l.LimitValue
			lim.Set |= domain.LimitMoneyAll
		case mapping.LimitTypeClickAll:
			lim.ClickAll = l.LimitValue
			lim.Set |= domain.LimitClickAll
		case mapping.LimitTypeShowAll:
			lim.ShowAll = l.LimitValue
			lim.Set |= domain.LimitShowAll
		}
		limitsByCampaign[l.CampaignID] = lim
	}

	hoursByCampaign := make(map[uuid.UUID]domain.Hours, len(hourRows))
	for _, row := range hourRows {
		if row == nil {
			continue
		}
		parsed, err := domain.ParseHours(strings.TrimSpace(row.Hours))
		if err != nil {
			parsed = domain.AllHours()
		}
		hoursByCampaign[row.CampaignID] = parsed
	}

	byID := make(map[uuid.UUID]*domain.Campaign, len(campaigns))
	next := make(map[uint32]domain.Campaign, len(campaigns))
	for _, row := range campaigns {
		if row == nil || row.BitID < 0 {
			continue
		}
		owner := uuid.Nil
		if row.OwnerID != nil {
			owner = *row.OwnerID
		}
		hours, known := hoursByCampaign[row.ID]
		if !known {
			hours = domain.AllHours()
			known = true
		}
		c := domain.Campaign{
			BitID:      uint32(row.BitID),
			ID:         row.ID,
			OwnerID:    owner,
			Title:      row.Title.String,
			Format:     formatOf(row.Format),
			Status:     statusOf(row.Status),
			Payment:    paymentOf(row.PaymentModel),
			Rotation:   rotationOf(row.CreativeRotationType),
			CPM:        row.Cpm,
			Categories: categoriesOf(row.Categories),
			Limits:     limitsByCampaign[row.ID],
			Hours:      hours,
			HoursKnown: known,
			Zone:       zoneOf(owner),
		}
		next[c.BitID] = c
		cp := next[c.BitID]
		byID[c.ID] = &cp
	}

	for _, cr := range creatives {
		if cr == nil {
			continue
		}
		c, ok := byID[cr.CampaignID]
		if !ok {
			continue
		}
		base := domain.Creative{
			ID:        cr.ID,
			Name:      cr.Name,
			Status:    statusOf(cr.Status),
			Weight:    cr.Weight,
			Start:     cr.StartAt.Unix(),
			TargetURL: cr.TargetUrl,
			Adomain:   append([]string(nil), cr.Adomain...),
			Positions: append([]int32(nil), cr.Positions...),
			CTR:       cr.Ctr,
		}
		if cr.EndAt != nil {
			base.End = cr.EndAt.Unix()
		}

		switch c.Format {
		case domain.FormatURL:
			uc := domain.URLCreative{Creative: base}
			if s, ok := urlByCreative[cr.ID]; ok {
				uc.RedirectURL = s.RedirectUrl
				uc.Tab = tabOf(s.TabBehavior)
			}
			c.URL = append(c.URL, uc)

		case domain.FormatVideo:
			vc := domain.VideoCreative{Creative: base}
			if s, ok := videoByCreative[cr.ID]; ok {
				vastURL, okURL := resolveOrSkip(s.VastUrl)
				if !okURL {
					slog.Warn("creative skipped: cdn not configured", "creative", cr.ID)
					continue
				}
				vc.VastURL = vastURL
				vc.Mimes = append([]string(nil), s.MimeTypes...)
				vc.Duration = int4Val(s.Duration)
				vc.Width = int4Val(s.Width)
				vc.Height = int4Val(s.Height)
				vc.SkipAfter = s.SkipAfter
				vc.Placement = s.Placement
				vc.Linearity = s.Linearity
				vc.StartDelay = s.StartDelay
				vc.PodSeq = s.PodSeq
				vc.RedirectURL = strVal(s.RedirectUrl)
				vc.VPAID = s.IsVpaid
				vc.Pixels = append([]byte(nil), s.Pixels...)
			}
			c.Video = append(c.Video, vc)

		case domain.FormatDisplay:
			dc := domain.DisplayCreative{Creative: base}
			if s, ok := displayByCreative[cr.ID]; ok {
				imageURL, okURL := resolveOrSkip(strVal(s.ImageUrl))
				if !okURL {
					slog.Warn("creative skipped: cdn not configured", "creative", cr.ID)
					continue
				}
				dc.Width = s.Width
				dc.Height = s.Height
				dc.ImageURL = imageURL
				dc.Mime = strVal(s.MimeType)
				dc.Alt = strVal(s.AltText)
				dc.IframeURL = strVal(s.IframeUrl)
				dc.RedirectURL = strVal(s.RedirectUrl)
				dc.Pixels = append([]byte(nil), s.Pixels...)
			}
			c.Display = append(c.Display, dc)

		case domain.FormatNative:
			if _, bad := brokenMedia[cr.ID]; bad {
				slog.Warn("creative skipped: cdn not configured", "creative", cr.ID)
				continue
			}
			nc := domain.NativeCreative{
				Creative: base,
				Version:  "1.2",
				Assets:   assetsByCreative[cr.ID],
				Trackers: trackersByCreative[cr.ID],
			}
			if s, ok := nativeByCreative[cr.ID]; ok {
				if s.NativeVersion != "" {
					nc.Version = s.NativeVersion
				}
				nc.LinkURL = s.LinkUrl
				nc.ClickTrackers = append([]string(nil), s.Clicktrackers...)
			}
			c.Native = append(c.Native, nc)
		}
	}

	for _, c := range byID {
		next[c.BitID] = *c
	}

	Replace(next)
	if b := budget.Current(); b != nil {
		b.ApplyAll(All())
	}
	return nil
}

// resolveOrSkip разворачивает cdn:// в публичный URL.
// false — ключ CDN, а хранилище не настроено: креатив в торги не идёт.
func resolveOrSkip(raw string) (string, bool) {
	return media.Resolve(raw)
}

func strVal(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func int4Val(v pgtype.Int4) int32 {
	if !v.Valid {
		return 0
	}
	return v.Int32
}

func numericVal(v pgtype.Numeric) string {
	if !v.Valid || v.Int == nil {
		return ""
	}
	if v.Exp == 0 {
		return v.Int.String()
	}
	r := new(big.Rat).SetInt(v.Int)
	ten := big.NewInt(10)
	if v.Exp > 0 {
		pow := new(big.Int).Exp(ten, big.NewInt(int64(v.Exp)), nil)
		r.Mul(r, new(big.Rat).SetInt(pow))
		return r.FloatString(0)
	}
	pow := new(big.Int).Exp(ten, big.NewInt(int64(-v.Exp)), nil)
	r.Quo(r, new(big.Rat).SetInt(pow))
	return r.FloatString(int(-v.Exp))
}

func formatOf(v mapping.FormatType) domain.Format {
	switch v {
	case mapping.FormatTypeUrl:
		return domain.FormatURL
	case mapping.FormatTypeVideo:
		return domain.FormatVideo
	case mapping.FormatTypeNative:
		return domain.FormatNative
	case mapping.FormatTypeDisplay:
		return domain.FormatDisplay
	default:
		return 0
	}
}

func statusOf(v mapping.StatusType) domain.Status {
	switch v {
	case mapping.StatusTypeActive:
		return domain.StatusActive
	case mapping.StatusTypeInactive:
		return domain.StatusInactive
	case mapping.StatusTypeBlocked:
		return domain.StatusBlocked
	case mapping.StatusTypeDeleted:
		return domain.StatusDeleted
	case mapping.StatusTypeModerated:
		return domain.StatusModerated
	default:
		return 0
	}
}

func paymentOf(v mapping.PaymentModelType) domain.Payment {
	switch v {
	case mapping.PaymentModelTypePerShow:
		return domain.PaymentPerShow
	case mapping.PaymentModelTypePerClick:
		return domain.PaymentPerClick
	default:
		return 0
	}
}

func rotationOf(v mapping.CreativeRotationType) domain.Rotation {
	switch v {
	case mapping.CreativeRotationTypeRandom:
		return domain.RotationRandom
	case mapping.CreativeRotationTypeWeight:
		return domain.RotationWeight
	case mapping.CreativeRotationTypeCtrBased:
		return domain.RotationCTR
	default:
		return domain.RotationWeight
	}
}

func tabOf(v mapping.TabBehaviorType) domain.TabBehavior {
	switch v {
	case mapping.TabBehaviorTypeIntermediatePage:
		return domain.TabIntermediatePage
	default:
		return domain.TabRedirect302
	}
}

func nativeKindOf(v mapping.NativeAssetKind) domain.NativeKind {
	switch v {
	case mapping.NativeAssetKindTitle:
		return domain.NativeTitle
	case mapping.NativeAssetKindText:
		return domain.NativeText
	case mapping.NativeAssetKindSponsored:
		return domain.NativeSponsored
	case mapping.NativeAssetKindCta:
		return domain.NativeCTA
	case mapping.NativeAssetKindRating:
		return domain.NativeRating
	case mapping.NativeAssetKindLikes:
		return domain.NativeLikes
	case mapping.NativeAssetKindDownloads:
		return domain.NativeDownloads
	case mapping.NativeAssetKindPrice:
		return domain.NativePrice
	case mapping.NativeAssetKindSalePrice:
		return domain.NativeSalePrice
	case mapping.NativeAssetKindPhone:
		return domain.NativePhone
	case mapping.NativeAssetKindAddress:
		return domain.NativeAddress
	case mapping.NativeAssetKindDisplayUrl:
		return domain.NativeDisplayURL
	case mapping.NativeAssetKindHtml:
		return domain.NativeHTML
	case mapping.NativeAssetKindIcon:
		return domain.NativeIcon
	case mapping.NativeAssetKindImage:
		return domain.NativeImage
	case mapping.NativeAssetKindVideo:
		return domain.NativeVideo
	default:
		return 0
	}
}

func categoriesOf(raw []mapping.IabCategoryType) domain.Categories {
	var out domain.Categories
	for _, item := range raw {
		switch item {
		case mapping.IabCategoryTypeIAB24:
			out |= domain.CategoryIAB24
		case mapping.IabCategoryTypeIAB253:
			out |= domain.CategoryIAB25_3
		case mapping.IabCategoryTypeIAB19:
			out |= domain.CategoryIAB19
		case mapping.IabCategoryTypeIAB18:
			out |= domain.CategoryIAB18
		case mapping.IabCategoryTypeIAB17:
			out |= domain.CategoryIAB17
		case mapping.IabCategoryTypeIAB16:
			out |= domain.CategoryIAB16
		case mapping.IabCategoryTypeIAB15:
			out |= domain.CategoryIAB15
		case mapping.IabCategoryTypeIAB14:
			out |= domain.CategoryIAB14
		case mapping.IabCategoryTypeIAB13:
			out |= domain.CategoryIAB13
		case mapping.IabCategoryTypeIAB12:
			out |= domain.CategoryIAB12
		case mapping.IabCategoryTypeIAB9:
			out |= domain.CategoryIAB9
		case mapping.IabCategoryTypeIAB8:
			out |= domain.CategoryIAB8
		case mapping.IabCategoryTypeIAB7:
			out |= domain.CategoryIAB7
		case mapping.IabCategoryTypeIAB3:
			out |= domain.CategoryIAB3
		case mapping.IabCategoryTypeIAB2:
			out |= domain.CategoryIAB2
		}
	}
	return out
}

func zoneOf(owner uuid.UUID) string {
	zone, ok := usersettings.Lookup(owner)
	if !ok {
		return ""
	}
	return zone
}
