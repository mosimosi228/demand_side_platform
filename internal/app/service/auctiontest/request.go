package auctiontest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	mapping "ad-network/demand/internal/infra/db/maps"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/adcom1"
	"github.com/prebid/openrtb/v20/openrtb2"
)

type builtRequest struct {
	Auction AuctionInfo
	Params  []AppliedParam
	Request openrtb2.BidRequest
}

type applied struct {
	list []AppliedParam
}

func (a *applied) add(key, label, value, origin string) {
	if origin == originEmpty && value == "" {
		value = "—"
	}
	a.list = append(a.list, AppliedParam{Key: key, Label: label, Value: value, Origin: origin})
}

func loadAuction(ctx context.Context, auctionID uuid.UUID) (AuctionInfo, error) {
	if db.Q == nil {
		return AuctionInfo{}, fmt.Errorf("db is not configured")
	}
	row, err := db.Q.GetAuction(ctx, auctionID)
	if err != nil {
		return AuctionInfo{}, db.MapRead(err)
	}
	return AuctionInfo{
		ID:           row.ID,
		Title:        row.Title.String,
		Format:       string(row.Format),
		Status:       string(row.Status),
		FloorPrice:   row.FloorPrice,
		IsFixedPrice: row.IsFixedPrice,
	}, nil
}

func hasBidRequest(raw json.RawMessage) bool {
	body := bytes.TrimSpace(raw)
	return len(body) > 0 && !bytes.Equal(body, []byte("null"))
}

func parseBidRequest(raw json.RawMessage) (openrtb2.BidRequest, error) {
	var probe any
	if err := json.Unmarshal(raw, &probe); err != nil {
		return openrtb2.BidRequest{}, fmt.Errorf("%w: bid_request не JSON", domain.ErrValidation)
	}
	if _, ok := probe.(map[string]any); !ok {
		return openrtb2.BidRequest{}, fmt.Errorf("%w: bid_request должен быть объектом", domain.ErrValidation)
	}
	var req openrtb2.BidRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return openrtb2.BidRequest{}, fmt.Errorf("%w: bid_request", domain.ErrValidation)
	}
	return req, nil
}

// RequestFromBody берёт указанный JSON как OpenRTB BidRequest и не подмешивает поля формы.
func RequestFromBody(ctx context.Context, auctionID uuid.UUID, raw json.RawMessage) (builtRequest, error) {
	info, err := loadAuction(ctx, auctionID)
	if err != nil {
		return builtRequest{}, err
	}
	req, err := parseBidRequest(raw)
	if err != nil {
		return builtRequest{}, err
	}
	var applied applied
	applied.add("bid_request", "Bid request", "тело запроса", originSpecified)
	return builtRequest{Auction: info, Params: applied.list, Request: req}, nil
}

// BuildRequest заполняет пропущенные таргеты из справочников и собирает OpenRTB BidRequest.
func BuildRequest(ctx context.Context, auctionID uuid.UUID, in Params) (builtRequest, error) {
	if db.Q == nil {
		return builtRequest{}, fmt.Errorf("db is not configured")
	}
	row, err := db.Q.GetAuction(ctx, auctionID)
	if err != nil {
		return builtRequest{}, db.MapRead(err)
	}

	info := AuctionInfo{
		ID:           row.ID,
		Title:        row.Title.String,
		Format:       string(row.Format),
		Status:       string(row.Status),
		FloorPrice:   row.FloorPrice,
		IsFixedPrice: row.IsFixedPrice,
	}

	var applied applied
	device := &openrtb2.Device{
		UA: "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	}

	wantIPv6, ipv6Origin := pickBool(in.IsIPv6)
	applied.add("is_ipv6", "IPv6", boolLabel(wantIPv6), ipv6Origin)

	ip, ipOrigin := pickString(strings.TrimSpace(in.IP), ipv4Samples)
	if wantIPv6 {
		ip, ipOrigin = pickString(strings.TrimSpace(in.IP), ipv6Samples)
	}
	if ipOrigin == originEmpty {
		if wantIPv6 {
			ip, ipOrigin = "2001:db8::10", originRandom
		} else {
			ip, ipOrigin = "203.0.113.10", originRandom
		}
	}
	if wantIPv6 {
		device.IPv6 = ip
	} else {
		device.IP = ip
	}
	applied.add("ip", "IP", ip, ipOrigin)

	mobile, mobileOrigin := pickBool(in.IsMobileNetwork)
	conn := adcom1.ConnectionWIFI
	if mobile {
		conn = adcom1.ConnectionCellular
	}
	device.ConnectionType = &conn
	applied.add("is_mobile_network", "Мобильная сеть", boolLabel(mobile), mobileOrigin)

	dt, dtOrigin := pickInt32(in.DeviceType, deviceTypes)
	if dtOrigin != originEmpty && dt > 0 {
		device.DeviceType = adcom1.DeviceType(dt)
	}
	applied.add("device_type", "Тип устройства", strconv.Itoa(int(dt)), dtOrigin)

	inApp, inAppOrigin := pickBool(in.IsInApp)
	inApp, inAppOrigin, err = fillDictTargets(ctx, device, in, &applied, inApp, inAppOrigin)
	if err != nil {
		return builtRequest{}, err
	}
	applied.add("is_in_app", "In-app / In-web", inventoryLabel(inApp), inAppOrigin)

	siteID, siteOrigin := pickString(strings.TrimSpace(in.SiteID), sampleSites)
	spotID, spotOrigin := pickString(strings.TrimSpace(in.SpotID), sampleSpots)
	domain, domainOrigin := pickString(strings.TrimSpace(in.Domain), sampleDomains)
	applied.add("site_id", "Площадка", siteID, siteOrigin)
	applied.add("spot_id", "Спот", spotID, spotOrigin)
	applied.add("domain", "Домен", domain, domainOrigin)

	cats, catOrigin := pickCategories(in.Categories, allowsAdult(row.Categories))
	applied.add("categories", "Категории площадки", strings.Join(cats, ", "), catOrigin)

	sourceExtID, sourceName, sourceOrigin := "", "", originEmpty
	if err := pickSource(ctx, in.SourceID, &sourceExtID, &sourceName, &sourceOrigin); err != nil {
		return builtRequest{}, err
	}
	label := sourceExtID
	if sourceName != "" && sourceExtID != "" {
		label = sourceExtID + " · " + sourceName
	}
	applied.add("source_id", "Источник", label, sourceOrigin)

	floor := row.FloorPrice
	floorOrigin := originFloor
	if in.BidFloor != nil {
		floor = *in.BidFloor
		floorOrigin = originSpecified
	}
	applied.add("bidfloor", "Bidfloor", formatFloat(floor), floorOrigin)

	bcat := in.BCat
	bcatOrigin := originSpecified
	if bcat == nil {
		bcat = []string{}
		bcatOrigin = originEmpty
	}
	applied.add("bcat", "bcat", strings.Join(bcat, ", "), bcatOrigin)

	badv := in.BAdv
	badvOrigin := originSpecified
	if badv == nil {
		badv = []string{}
		badvOrigin = originEmpty
	}
	applied.add("badv", "badv", strings.Join(badv, ", "), badvOrigin)

	imp := openrtb2.Imp{
		ID:          "1",
		TagID:       spotID,
		BidFloor:    floor,
		BidFloorCur: "USD",
	}
	if err := fillImp(ctx, row.Format, in, &imp, &applied); err != nil {
		return builtRequest{}, err
	}

	req := openrtb2.BidRequest{
		ID:     "test-" + uuid.NewString()[:8],
		Imp:    []openrtb2.Imp{imp},
		TMax:   500,
		Cur:    []string{"USD"},
		BCat:   bcat,
		BAdv:   badv,
		Device: device,
	}
	attachInventory(&req, inApp, siteID, domain, cats)
	if inApp {
		bundle, bundleOrigin := pickString(strings.TrimSpace(in.Bundle), sampleBundles)
		if bundleOrigin == originEmpty {
			bundle, bundleOrigin = "com.example.app", originRandom
		}
		req.App.Bundle = bundle
		applied.add("bundle", "Bundle", bundle, bundleOrigin)
	}
	if sourceExtID != "" {
		raw, _ := json.Marshal(map[string]string{"id": sourceExtID, "name": sourceName})
		req.Source = &openrtb2.Source{Ext: raw}
	}

	return builtRequest{Auction: info, Params: applied.list, Request: req}, nil
}

func attachInventory(req *openrtb2.BidRequest, inApp bool, siteID, domain string, cats []string) {
	if inApp {
		req.App = &openrtb2.App{ID: siteID, Domain: domain, Cat: cats}
		return
	}
	req.Site = &openrtb2.Site{
		ID:     siteID,
		Domain: domain,
		Page:   "https://" + domain + "/test-page",
		Cat:    cats,
	}
}

func fillDictTargets(ctx context.Context, device *openrtb2.Device, in Params, applied *applied, inApp bool, inAppOrigin string) (bool, string, error) {
	countries, err := db.Q.ListTargetCountries(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if code, name, origin := pickDict(in.CountryID, countries, func(r *mapping.TargetCountry) (int64, string, string) {
		if r == nil {
			return 0, "", ""
		}
		return r.ID, r.Code, r.Name
	}); origin != originEmpty && code != "" {
		device.Geo = &openrtb2.Geo{Country: code}
		applied.add("country_id", "Страна", name+" ("+code+")", origin)
	} else {
		applied.add("country_id", "Страна", "", originEmpty)
	}

	isps, err := db.Q.ListTargetISPs(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if name, label, origin := pickDict(in.ISPID, isps, func(r *mapping.TargetIsp) (int64, string, string) {
		if r == nil {
			return 0, "", ""
		}
		return r.ID, r.Name, r.Name
	}); origin != originEmpty && name != "" {
		raw, _ := json.Marshal(map[string]string{"isp": name})
		device.Ext = raw
		applied.add("isp_id", "ISP", label, origin)
	} else {
		applied.add("isp_id", "ISP", "", originEmpty)
	}

	carriers, err := db.Q.ListTargetCarriers(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if name, label, origin := pickDict(in.CarrierID, carriers, func(r *mapping.TargetCarrier) (int64, string, string) {
		if r == nil {
			return 0, "", ""
		}
		return r.ID, r.Name, r.Name
	}); origin != originEmpty && name != "" {
		device.Carrier = name
		applied.add("carrier_id", "Оператор", label, origin)
	} else {
		applied.add("carrier_id", "Оператор", "", originEmpty)
	}

	oses, err := db.Q.ListTargetOperatingSystems(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if name, label, origin := pickDict(in.OSID, oses, func(r *mapping.TargetOperatingSystem) (int64, string, string) {
		if r == nil {
			return 0, "", ""
		}
		return r.ID, r.Name, r.Name
	}); origin != originEmpty && name != "" {
		device.OS = name
		applied.add("os_id", "ОС", label, origin)
	} else {
		applied.add("os_id", "ОС", "", originEmpty)
	}

	models, err := db.Q.ListTargetDeviceModels(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if name, label, origin := pickDict(in.DeviceModelID, models, func(r *mapping.TargetDeviceModel) (int64, string, string) {
		if r == nil {
			return 0, "", ""
		}
		return r.ID, r.Name, r.Name
	}); origin != originEmpty && name != "" {
		device.Model = name
		applied.add("device_model_id", "Модель", label, origin)
	} else {
		applied.add("device_model_id", "Модель", "", originEmpty)
	}

	langs, err := db.Q.ListTargetDeviceLanguages(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if code, label, origin := pickDict(in.DeviceLangID, langs, func(r *mapping.TargetDeviceLanguage) (int64, string, string) {
		if r == nil {
			return 0, "", ""
		}
		return r.ID, r.Code, r.Name
	}); origin != originEmpty && code != "" {
		device.Language = code
		applied.add("device_lang_id", "Язык", label+" ("+code+")", origin)
	} else {
		applied.add("device_lang_id", "Язык", "", originEmpty)
	}

	return fillBrowser(ctx, device, in, applied, inApp, inAppOrigin)
}

func fillBrowser(ctx context.Context, device *openrtb2.Device, in Params, applied *applied, inApp bool, inAppOrigin string) (bool, string, error) {
	versions, err := db.Q.ListTargetBrowserVersionDetails(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	browsers, err := db.Q.ListTargetBrowsers(ctx)
	if err != nil {
		return inApp, inAppOrigin, err
	}

	var brand, version, brandOrigin, verOrigin string
	if in.ClientVersionID != nil {
		for _, row := range versions {
			if row != nil && row.ID == *in.ClientVersionID {
				brand, version, verOrigin = row.BrowserName, row.Version, originSpecified
				brandOrigin = originSpecified
				break
			}
		}
		if verOrigin == "" {
			verOrigin, brandOrigin = originEmpty, originEmpty
		}
	}
	if brand == "" && in.ClientID != nil {
		for _, row := range browsers {
			if row != nil && row.ID == *in.ClientID {
				brand, brandOrigin = row.Name, originSpecified
				break
			}
		}
		if brand == "" {
			brandOrigin = originEmpty
		}
		if version == "" {
			for _, row := range versions {
				if row != nil && in.ClientID != nil && row.BrowserID == *in.ClientID {
					version, verOrigin = row.Version, originRandom
					break
				}
			}
			if version == "" {
				verOrigin = originEmpty
			}
		}
	}
	if brand == "" && in.ClientID == nil && in.ClientVersionID == nil {
		fitVersions := versions[:0]
		for _, row := range versions {
			if row != nil && clientFits(row.BrowserName, inApp) {
				fitVersions = append(fitVersions, row)
			}
		}
		fitBrowsers := browsers[:0]
		for _, row := range browsers {
			if row != nil && clientFits(row.Name, inApp) {
				fitBrowsers = append(fitBrowsers, row)
			}
		}
		if row, ok := pickOne(fitVersions); ok && row != nil {
			brand, version, brandOrigin, verOrigin = row.BrowserName, row.Version, originRandom, originRandom
		} else if browser, ok := pickOne(fitBrowsers); ok && browser != nil {
			brand, brandOrigin = browser.Name, originRandom
			verOrigin = originEmpty
		} else {
			brandOrigin, verOrigin = originEmpty, originEmpty
		}
	}

	applied.add("client_id", "Браузер", brand, emptyIf(brandOrigin, brand))
	applied.add("client_version_id", "Версия браузера", version, emptyIf(verOrigin, version))
	if brand == "" {
		return inApp, inAppOrigin, nil
	}
	suaBrand, nextInApp, nextOrigin, webview, err := alignClient(brand, inApp, inAppOrigin, in.IsInApp)
	if err != nil {
		return inApp, inAppOrigin, err
	}
	if webview {
		markWebview(device)
	}
	var parts []string
	if version != "" {
		parts = strings.Split(version, ".")
	}
	device.SUA = &openrtb2.UserAgent{Browsers: []openrtb2.BrandVersion{{Brand: suaBrand, Version: parts}}}
	return nextInApp, nextOrigin, nil
}

// clientFits оставляет случайный выбор совместимым с in-app или in-web.
// Имя без суффикса подходит обоим: так вели себя старые строки справочника.
func clientFits(name string, inApp bool) bool {
	_, kind, ok := bidrequest.SplitClientName(name)
	if !ok {
		return true
	}
	switch kind {
	case bidrequest.ClientWebview:
		return true
	case bidrequest.ClientApp:
		return inApp
	case bidrequest.ClientBrowser:
		return !inApp
	default:
		return true
	}
}

// alignClient ставит app или site по суффиксу и отделяет бренд для sua.
// Явный In-app / In-web, который противоречит (App) или (Browser), — ошибка.
// (Webview) оставляет выбор формы и ставит device.ext.is_webview.
func alignClient(fullName string, inApp bool, origin string, specified *bool) (string, bool, string, bool, error) {
	base, kind, ok := bidrequest.SplitClientName(fullName)
	if !ok {
		return strings.TrimSpace(fullName), inApp, origin, false, nil
	}
	switch kind {
	case bidrequest.ClientApp:
		if specified != nil && !*specified {
			return "", false, "", false, fmt.Errorf("%w: клиент (App) только для in-app", domain.ErrValidation)
		}
		return base, true, originSpecified, false, nil
	case bidrequest.ClientBrowser:
		if specified != nil && *specified {
			return "", false, "", false, fmt.Errorf("%w: клиент (Browser) только для in-web", domain.ErrValidation)
		}
		return base, false, originSpecified, false, nil
	case bidrequest.ClientWebview:
		return base, inApp, origin, true, nil
	default:
		return base, inApp, origin, false, nil
	}
}

func markWebview(device *openrtb2.Device) {
	ext := map[string]any{}
	if len(device.Ext) > 0 {
		_ = json.Unmarshal(device.Ext, &ext)
	}
	ext["is_webview"] = 1
	raw, err := json.Marshal(ext)
	if err != nil {
		return
	}
	device.Ext = raw
}

func requestPos(in Params) (*adcom1.PlacementPosition, string, string, error) {
	if in.Pos == nil {
		return nil, "", originEmpty, nil
	}
	v := *in.Pos
	if v < 0 || v > 17 {
		return nil, "", "", fmt.Errorf("%w: позиция от 0 до 17", domain.ErrValidation)
	}
	p := adcom1.PlacementPosition(v)
	return &p, positionLabel(v), originSpecified, nil
}

func positionLabel(v int32) string {
	if v < 0 || int(v) >= len(adPositionNames) {
		return strconv.Itoa(int(v))
	}
	return strconv.Itoa(int(v)) + " · " + adPositionNames[v]
}

func fillImp(_ context.Context, format mapping.FormatType, in Params, imp *openrtb2.Imp, applied *applied) error {
	pos, posValue, posOrigin, err := requestPos(in)
	if err != nil {
		return err
	}
	if format != mapping.FormatTypeUrl {
		applied.add("pos", "Позиция", posValue, posOrigin)
	}
	switch format {
	case mapping.FormatTypeDisplay:
		w, h, sizeOrigin := pickBannerSize(in.BannerW, in.BannerH)
		applied.add("banner_size", "Размер баннера", fmt.Sprintf("%dx%d", w, h), sizeOrigin)
		mime, mimeOrigin := pickString(strings.TrimSpace(in.BannerMIME), bannerMIMEs)
		applied.add("banner_mime", "MIME баннера", mime, mimeOrigin)
		noIframe, iframeOrigin := false, originEmpty
		if in.BannerNoIframe != nil {
			noIframe, iframeOrigin = *in.BannerNoIframe, originSpecified
		}
		applied.add("banner_no_iframe", "Запрет iframe", boolLabel(noIframe), iframeOrigin)
		banner := &openrtb2.Banner{
			W:      &w,
			H:      &h,
			Format: []openrtb2.Format{{W: w, H: h}},
		}
		if mime != "" {
			banner.MIMEs = []string{mime}
		}
		if noIframe {
			banner.BType = []openrtb2.BannerAdType{openrtb2.BannerAdTypeIframe}
		}
		banner.Pos = pos
		imp.Banner = banner
	case mapping.FormatTypeVideo:
		mimes := in.VideoMIMEs
		mimeOrigin := originSpecified
		if mimes == nil {
			if one, ok := pickOne(videoMIMEs); ok {
				mimes = []string{one}
				mimeOrigin = originRandom
			} else {
				mimes = []string{"video/mp4"}
				mimeOrigin = originRandom
			}
		}
		applied.add("video_mimes", "MIME видео", strings.Join(mimes, ", "), mimeOrigin)
		minDur, minOrigin := int64(1), originRandom
		if in.VideoMinDuration != nil {
			minDur, minOrigin = *in.VideoMinDuration, originSpecified
		}
		maxDur, maxOrigin := int64(60), originRandom
		if in.VideoMaxDuration != nil {
			maxDur, maxOrigin = *in.VideoMaxDuration, originSpecified
		}
		applied.add("video_minduration", "Мин. длительность", strconv.FormatInt(minDur, 10)+"с", minOrigin)
		applied.add("video_maxduration", "Макс. длительность", strconv.FormatInt(maxDur, 10)+"с", maxOrigin)
		placement, pOrigin := pickInt32(in.VideoPlacement, videoPlacements)
		linearity, lOrigin := pickInt32(in.VideoLinearity, videoLinear)
		startDelay, sOrigin := pickInt32(in.VideoStartDelay, []int32{0, -1, -2})
		skip, skipOrigin := int8(1), originRandom
		if in.VideoSkip != nil {
			skip, skipOrigin = *in.VideoSkip, originSpecified
		} else if v, ok := pickOne([]int8{0, 1}); ok {
			skip = v
		}
		applied.add("video_placement", "Placement", strconv.Itoa(int(placement)), pOrigin)
		applied.add("video_linearity", "Linearity", strconv.Itoa(int(linearity)), lOrigin)
		applied.add("video_startdelay", "Start delay", strconv.Itoa(int(startDelay)), sOrigin)
		applied.add("video_skip", "Skip", strconv.Itoa(int(skip)), skipOrigin)
		sd := adcom1.StartDelay(startDelay)
		w, h := int64(640), int64(360)
		imp.Video = &openrtb2.Video{
			MIMEs:       mimes,
			MinDuration: minDur,
			MaxDuration: maxDur,
			W:           &w,
			H:           &h,
			Placement:   adcom1.VideoPlacementSubtype(placement),
			Linearity:   adcom1.LinearityMode(linearity),
			StartDelay:  &sd,
			Skip:        &skip,
			Pos:         pos,
			Protocols:   []adcom1.MediaCreativeSubtype{adcom1.CreativeVAST20, adcom1.CreativeVAST30},
		}
	case mapping.FormatTypeNative:
		ctxVal, ctxOrigin := pickInt32(in.NativeContext, nativeContexts)
		plcmt, plcmtOrigin := pickInt32(in.NativePlcmtType, nativePlcmts)
		applied.add("native_context", "Native context", strconv.Itoa(int(ctxVal)), ctxOrigin)
		applied.add("native_plcmttype", "Native placement", strconv.Itoa(int(plcmt)), plcmtOrigin)
		body := map[string]any{
			"ver":       "1.2",
			"context":   ctxVal,
			"plcmttype": plcmt,
			"assets": []map[string]any{
				{"id": 1, "required": 1, "title": map[string]any{"len": 140}},
				{"id": 2, "required": 1, "img": map[string]any{"type": 3, "wmin": 100, "hmin": 100}},
			},
		}
		if pos != nil {
			body["pos"] = int32(*pos)
		}
		raw, _ := json.Marshal(map[string]any{"native": body})
		imp.Native = &openrtb2.Native{Ver: "1.2", Request: string(raw)}
	case mapping.FormatTypeUrl:
		// URL-аукционам не нужен объект banner/video/native.
	}
	return nil
}

func pickSource(ctx context.Context, specified *string, extID, name, origin *string) error {
	*origin = originEmpty
	sources, err := db.Q.ListSources(ctx)
	if err != nil {
		return err
	}
	if specified != nil && strings.TrimSpace(*specified) != "" {
		raw := strings.TrimSpace(*specified)
		if id, err := uuid.Parse(raw); err == nil {
			row, err := db.Q.GetSource(ctx, id)
			if err == nil && row != nil {
				*extID, *name, *origin = row.SourceID, row.Name, originSpecified
				return nil
			}
		}
		if row, err := db.Q.GetSourceBySourceID(ctx, raw); err == nil && row != nil {
			*extID, *name, *origin = row.SourceID, row.Name, originSpecified
			return nil
		}
		*origin = originEmpty
		return nil
	}
	if row, ok := pickOne(nonNil(sources)); ok && row != nil {
		*extID, *name, *origin = row.SourceID, row.Name, originRandom
	}
	return nil
}

func pickBannerSize(w, h *int64) (int64, int64, string) {
	if w != nil && h != nil && *w > 0 && *h > 0 {
		return *w, *h, originSpecified
	}
	if size, ok := pickOne(iabBannerSizes); ok {
		return size[0], size[1], originRandom
	}
	return 300, 250, originRandom
}

func pickCategories(specified []string, allowAdult bool) ([]string, string) {
	if specified != nil {
		return specified, originSpecified
	}
	pool := make([]string, 0, len(categoryCodes))
	for _, code := range categoryCodes {
		if code == "IAB25-3" && !allowAdult {
			continue
		}
		pool = append(pool, code)
	}
	if one, ok := pickOne(pool); ok {
		return []string{one}, originRandom
	}
	return nil, originEmpty
}

func allowsAdult(cats []mapping.IabCategoryType) bool {
	for _, cat := range cats {
		if cat == mapping.IabCategoryTypeIAB253 {
			return true
		}
	}
	return false
}

func pickDict[T any](id *int64, rows []T, extract func(T) (int64, string, string)) (value, label, origin string) {
	if id != nil {
		for _, row := range rows {
			gotID, val, name := extract(row)
			if gotID == *id && val != "" {
				return val, firstNonEmpty(name, val), originSpecified
			}
		}
		return "", "", originEmpty
	}
	if row, ok := pickOne(rows); ok {
		_, val, name := extract(row)
		if val != "" {
			return val, firstNonEmpty(name, val), originRandom
		}
	}
	return "", "", originEmpty
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func emptyIf(origin, value string) string {
	if value == "" {
		return originEmpty
	}
	return origin
}

func nonNil[T any](list []*T) []*T {
	out := make([]*T, 0, len(list))
	for _, item := range list {
		if item != nil {
			out = append(out, item)
		}
	}
	return out
}

var ipv4Samples = []string{"203.0.113.10", "198.51.100.10", "192.0.2.10"}

var ipv6Samples = []string{"2001:db8::10", "2001:db8::20", "2001:db8::30"}
