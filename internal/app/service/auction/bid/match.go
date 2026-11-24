package bid

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
	"unicode/utf8"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

var categoryCodes = []struct {
	bit  domain.Categories
	code string
}{
	{domain.CategoryIAB24, "IAB24"},
	{domain.CategoryIAB25_3, "IAB25-3"},
	{domain.CategoryIAB19, "IAB19"},
	{domain.CategoryIAB18, "IAB18"},
	{domain.CategoryIAB17, "IAB17"},
	{domain.CategoryIAB16, "IAB16"},
	{domain.CategoryIAB15, "IAB15"},
	{domain.CategoryIAB14, "IAB14"},
	{domain.CategoryIAB13, "IAB13"},
	{domain.CategoryIAB12, "IAB12"},
	{domain.CategoryIAB9, "IAB9"},
	{domain.CategoryIAB8, "IAB8"},
	{domain.CategoryIAB7, "IAB7"},
	{domain.CategoryIAB3, "IAB3"},
	{domain.CategoryIAB2, "IAB2"},
}

// CampaignOK checks status, format, payment and bcat on the hot path without allocating.
func CampaignOK(c domain.Campaign, a domain.Auction, req *openrtb2.BidRequest) bool {
	if c.Status != domain.StatusActive {
		return false
	}
	if c.Format != a.Format || c.Payment != a.Payment {
		return false
	}
	if req != nil && len(req.BCat) > 0 && blockedCategory(c.Categories, req.BCat) != "" {
		return false
	}
	return true
}

// ExplainCampaign explains why a campaign was rejected. Called only when tracing.
func ExplainCampaign(c domain.Campaign, found bool, a domain.Auction, req *openrtb2.BidRequest) string {
	if !found {
		return "Кампания не найдена в in-memory каталоге кампаний"
	}
	if c.Status != domain.StatusActive {
		return fmt.Sprintf("Кампания не активна (статус: %s)", trace.StatusLabel(c.Status))
	}
	if c.Format != a.Format {
		return "Формат кампании не совпадает с форматом аукциона"
	}
	if c.Payment != a.Payment {
		return "Модель оплаты кампании не совпадает с аукционом"
	}
	if req != nil && len(req.BCat) > 0 {
		if hit := blockedCategory(c.Categories, req.BCat); hit != "" {
			return fmt.Sprintf("Категория кампании %s заблокирована в bcat запроса", hit)
		}
	}
	return ""
}

func blockedCategory(cats domain.Categories, bcat []string) string {
	if cats == 0 || len(bcat) == 0 {
		return ""
	}
	for _, entry := range categoryCodes {
		if cats&entry.bit == 0 {
			continue
		}
		for _, blocked := range bcat {
			b := strings.TrimSpace(blocked)
			if b == "" {
				continue
			}
			if strings.EqualFold(entry.code, b) ||
				strings.HasPrefix(strings.ToUpper(entry.code), strings.ToUpper(b)+"-") ||
				strings.HasPrefix(strings.ToUpper(b), strings.ToUpper(entry.code)+"-") {
				return entry.code
			}
		}
	}
	return ""
}

// CreativeBaseOK checks shared creative fields (status, schedule, badv) without allocating.
func CreativeBaseOK(c domain.Creative, now int64, badv []string) bool {
	if c.Status != domain.StatusActive {
		return false
	}
	if c.Start > 0 && now < c.Start {
		return false
	}
	if c.End > 0 && now > c.End {
		return false
	}
	if len(badv) > 0 && blockedAdomain(c.Adomain, badv) != "" {
		return false
	}
	return true
}

// ExplainCreativeBase explains why a creative failed shared checks. Called only when tracing.
func ExplainCreativeBase(c domain.Creative, now int64, badv []string) string {
	if c.Status != domain.StatusActive {
		return fmt.Sprintf("статус %s", trace.StatusLabel(c.Status))
	}
	if c.Start > 0 && now < c.Start {
		return fmt.Sprintf("дата старта ещё не наступила (%s)", time.Unix(c.Start, 0).UTC().Format("02.01.2006 15:04"))
	}
	if c.End > 0 && now > c.End {
		return fmt.Sprintf("срок показа истёк (%s)", time.Unix(c.End, 0).UTC().Format("02.01.2006 15:04"))
	}
	if len(badv) > 0 {
		if hit := blockedAdomain(c.Adomain, badv); hit != "" {
			return fmt.Sprintf("домен рекламодателя %s заблокирован в badv", hit)
		}
	}
	return ""
}

func blockedAdomain(adomains, badv []string) string {
	for _, ad := range adomains {
		a := normalizeHost(ad)
		if a == "" {
			continue
		}
		for _, blocked := range badv {
			b := normalizeHost(blocked)
			if b == "" {
				continue
			}
			if a == b || strings.HasSuffix(a, "."+b) {
				return ad
			}
		}
	}
	return ""
}

func normalizeHost(raw string) string {
	h := strings.ToLower(strings.TrimSpace(raw))
	h = strings.TrimPrefix(h, "https://")
	h = strings.TrimPrefix(h, "http://")
	if idx := strings.IndexByte(h, '/'); idx >= 0 {
		h = h[:idx]
	}
	h = strings.TrimPrefix(h, "www.")
	return strings.TrimSuffix(h, ".")
}

// URLCreativeOK reports whether a URL creative is ready for bidding.
func URLCreativeOK(c domain.URLCreative, now int64, badv []string) bool {
	if !CreativeBaseOK(c.Creative, now, badv) {
		return false
	}
	return c.RedirectURL != "" || c.TargetURL != ""
}

// ExplainURLCreative explains why a URL creative did not match.
func ExplainURLCreative(c domain.URLCreative, now int64, badv []string) string {
	if reason := ExplainCreativeBase(c.Creative, now, badv); reason != "" {
		return reason
	}
	if c.RedirectURL == "" && c.TargetURL == "" {
		return "не заполнены настройки URL (redirect_url)"
	}
	return ""
}

// DisplayCreativeOK reports whether a display creative matches imp[0].Banner.
func DisplayCreativeOK(c domain.DisplayCreative, banner *openrtb2.Banner, now int64, badv []string) bool {
	if !CreativeBaseOK(c.Creative, now, badv) {
		return false
	}
	if c.ImageURL == "" && c.IframeURL == "" {
		return false
	}
	if banner == nil {
		return false
	}
	if !bannerSizeMatch(c.Width, c.Height, banner) {
		return false
	}
	isIframe := c.IframeURL != ""
	for _, bt := range banner.BType {
		if isIframe && bt == openrtb2.BannerAdTypeIframe {
			return false
		}
		if !isIframe && bt == openrtb2.BannerAdTypeXHTMLBannerAd {
			return false
		}
	}
	if !isIframe && len(banner.MIMEs) > 0 && c.Mime != "" && !containsFold(banner.MIMEs, c.Mime) {
		return false
	}
	return true
}

// ExplainDisplayCreative explains why a display creative did not match.
func ExplainDisplayCreative(c domain.DisplayCreative, banner *openrtb2.Banner, now int64, badv []string) string {
	if reason := ExplainCreativeBase(c.Creative, now, badv); reason != "" {
		return reason
	}
	if c.ImageURL == "" && c.IframeURL == "" {
		return "не заполнены настройки баннера (нет картинки или iframe)"
	}
	if banner == nil {
		return "в запросе отсутствует imp.banner"
	}
	if !bannerSizeMatch(c.Width, c.Height, banner) {
		return fmt.Sprintf("размер баннера %dx%d не подходит под размеры в запросе (%s)", c.Width, c.Height, bannerSizesLabel(banner))
	}
	isIframe := c.IframeURL != ""
	for _, bt := range banner.BType {
		if isIframe && bt == openrtb2.BannerAdTypeIframe {
			return "iframe-баннеры запрещены в banner.btype"
		}
		if !isIframe && bt == openrtb2.BannerAdTypeXHTMLBannerAd {
			return "картиночные баннеры запрещены в banner.btype"
		}
	}
	if !isIframe && len(banner.MIMEs) > 0 && c.Mime != "" && !containsFold(banner.MIMEs, c.Mime) {
		return fmt.Sprintf("MIME %s не входит в banner.mimes (%s)", c.Mime, strings.Join(banner.MIMEs, ", "))
	}
	return ""
}

func bannerSizeMatch(w, h int32, banner *openrtb2.Banner) bool {
	if len(banner.Format) > 0 {
		for _, f := range banner.Format {
			if int32(f.W) == w && int32(f.H) == h {
				return true
			}
		}
		if banner.W != nil && banner.H != nil && int32(*banner.W) == w && int32(*banner.H) == h {
			return true
		}
		return false
	}
	if banner.W != nil && banner.H != nil && *banner.W > 0 && *banner.H > 0 {
		return int32(*banner.W) == w && int32(*banner.H) == h
	}
	return true
}

func bannerSizesLabel(banner *openrtb2.Banner) string {
	var sizes []string
	for _, f := range banner.Format {
		sizes = append(sizes, fmt.Sprintf("%dx%d", f.W, f.H))
	}
	if len(sizes) == 0 && banner.W != nil && banner.H != nil {
		sizes = append(sizes, fmt.Sprintf("%dx%d", *banner.W, *banner.H))
	}
	if len(sizes) == 0 {
		return "любой"
	}
	return strings.Join(sizes, ", ")
}

// VideoCreativeOK reports whether a video creative matches imp[0].Video.
func VideoCreativeOK(c domain.VideoCreative, video *openrtb2.Video, now int64, badv []string) bool {
	if !CreativeBaseOK(c.Creative, now, badv) {
		return false
	}
	if c.VastURL == "" || video == nil {
		return false
	}
	if len(video.MIMEs) > 0 && len(c.Mimes) > 0 && !anyIntersectFold(c.Mimes, video.MIMEs) {
		return false
	}
	if c.Duration > 0 {
		if video.MinDuration > 0 && int64(c.Duration) < video.MinDuration {
			return false
		}
		if video.MaxDuration > 0 && int64(c.Duration) > video.MaxDuration {
			return false
		}
	}
	if video.Linearity != 0 && c.Linearity != 0 && int32(video.Linearity) != c.Linearity {
		return false
	}
	if video.Placement != 0 && c.Placement != 0 && int32(video.Placement) != c.Placement {
		return false
	}
	if video.StartDelay != nil && int32(*video.StartDelay) != c.StartDelay {
		return false
	}
	if video.Skip != nil && *video.Skip == 0 && c.SkipAfter > 0 {
		return false
	}
	return true
}

// ExplainVideoCreative explains why a video creative did not match.
func ExplainVideoCreative(c domain.VideoCreative, video *openrtb2.Video, now int64, badv []string) string {
	if reason := ExplainCreativeBase(c.Creative, now, badv); reason != "" {
		return reason
	}
	if c.VastURL == "" {
		return "не заполнены настройки видео (нет vast_url)"
	}
	if video == nil {
		return "в запросе отсутствует imp.video"
	}
	if len(video.MIMEs) > 0 && len(c.Mimes) > 0 && !anyIntersectFold(c.Mimes, video.MIMEs) {
		return fmt.Sprintf("MIME видео (%s) не пересекается с video.mimes (%s)", strings.Join(c.Mimes, ", "), strings.Join(video.MIMEs, ", "))
	}
	if c.Duration > 0 {
		if video.MinDuration > 0 && int64(c.Duration) < video.MinDuration {
			return fmt.Sprintf("длительность %dс меньше minduration (%dс)", c.Duration, video.MinDuration)
		}
		if video.MaxDuration > 0 && int64(c.Duration) > video.MaxDuration {
			return fmt.Sprintf("длительность %dс больше maxduration (%dс)", c.Duration, video.MaxDuration)
		}
	}
	if video.Linearity != 0 && c.Linearity != 0 && int32(video.Linearity) != c.Linearity {
		return fmt.Sprintf("linearity креатива (%d) не совпадает с запросом (%d)", c.Linearity, video.Linearity)
	}
	if video.Placement != 0 && c.Placement != 0 && int32(video.Placement) != c.Placement {
		return fmt.Sprintf("placement креатива (%d) не совпадает с запросом (%d)", c.Placement, video.Placement)
	}
	if video.StartDelay != nil && int32(*video.StartDelay) != c.StartDelay {
		return fmt.Sprintf("startdelay креатива (%d) не совпадает с запросом (%d)", c.StartDelay, *video.StartDelay)
	}
	if video.Skip != nil && *video.Skip == 0 && c.SkipAfter > 0 {
		return fmt.Sprintf("запрос запрещает пропуск (skip=0), а у креатива skip_after=%d", c.SkipAfter)
	}
	return ""
}

// NativeCreativeOK reports whether a native creative satisfies all required assets in nativeReq.
func NativeCreativeOK(c domain.NativeCreative, nativeReq *NativeRequest, now int64, badv []string) bool {
	if !CreativeBaseOK(c.Creative, now, badv) {
		return false
	}
	if c.LinkURL == "" && c.TargetURL == "" {
		return false
	}
	if len(c.Assets) == 0 {
		return false
	}
	if nativeReq == nil || len(nativeReq.Assets) == 0 {
		return true
	}
	for _, reqAsset := range nativeReq.Assets {
		if reqAsset.Required != 1 {
			continue
		}
		if _, ok := matchNativeAsset(c.Assets, reqAsset); !ok {
			return false
		}
	}
	return true
}

// ExplainNativeCreative explains why a native creative did not match.
func ExplainNativeCreative(c domain.NativeCreative, nativeReq *NativeRequest, now int64, badv []string) string {
	if reason := ExplainCreativeBase(c.Creative, now, badv); reason != "" {
		return reason
	}
	if c.LinkURL == "" && c.TargetURL == "" {
		return "не заполнены настройки native (нет link_url)"
	}
	if len(c.Assets) == 0 {
		return "у native-креатива нет ассетов"
	}
	if nativeReq == nil || len(nativeReq.Assets) == 0 {
		return ""
	}
	var missing []string
	for _, reqAsset := range nativeReq.Assets {
		if reqAsset.Required != 1 {
			continue
		}
		if _, ok := matchNativeAsset(c.Assets, reqAsset); !ok {
			missing = append(missing, describeReqAsset(reqAsset))
		}
	}
	if len(missing) > 0 {
		return "не хватает обязательных ассетов запроса: " + strings.Join(missing, ", ")
	}
	return ""
}

func matchNativeAsset(assets []domain.NativeAsset, req NativeRequestAsset) (domain.NativeAsset, bool) {
	for _, a := range assets {
		if req.Title != nil {
			if a.Kind != domain.NativeTitle || a.Text == "" {
				continue
			}
			if req.Title.Len > 0 && utf8.RuneCountInString(a.Text) > req.Title.Len {
				continue
			}
			return a, true
		}
		if req.Img != nil {
			if req.Img.Type == 1 && a.Kind != domain.NativeIcon {
				continue
			}
			if req.Img.Type == 3 && a.Kind != domain.NativeImage {
				continue
			}
			if req.Img.Type != 1 && req.Img.Type != 3 && a.Kind != domain.NativeIcon && a.Kind != domain.NativeImage {
				continue
			}
			if a.ImageURL == "" {
				continue
			}
			if req.Img.W > 0 && a.Width > 0 && a.Width != req.Img.W {
				continue
			}
			if req.Img.H > 0 && a.Height > 0 && a.Height != req.Img.H {
				continue
			}
			if req.Img.WMin > 0 && a.Width > 0 && a.Width < req.Img.WMin {
				continue
			}
			if req.Img.HMin > 0 && a.Height > 0 && a.Height < req.Img.HMin {
				continue
			}
			if len(req.Img.MIMEs) > 0 && a.Mime != "" && !containsFold(req.Img.MIMEs, a.Mime) {
				continue
			}
			return a, true
		}
		if req.Video != nil {
			if a.Kind != domain.NativeVideo || a.VastURL == "" {
				continue
			}
			return a, true
		}
		if req.Data != nil {
			val := a.Text
			if val == "" {
				val = a.Number
			}
			if val == "" {
				continue
			}
			if a.Kind == domain.NativeTitle || a.Kind == domain.NativeIcon || a.Kind == domain.NativeImage || a.Kind == domain.NativeVideo {
				continue
			}
			if req.Data.Type > 0 && a.Code != req.Data.Type {
				continue
			}
			if req.Data.Len > 0 && utf8.RuneCountInString(val) > req.Data.Len {
				continue
			}
			return a, true
		}
	}
	return domain.NativeAsset{}, false
}

func describeReqAsset(req NativeRequestAsset) string {
	switch {
	case req.Title != nil:
		if req.Title.Len > 0 {
			return fmt.Sprintf("title (до %d симв.)", req.Title.Len)
		}
		return "title"
	case req.Img != nil:
		kind := "img"
		if req.Img.Type == 1 {
			kind = "icon"
		}
		if req.Img.W > 0 && req.Img.H > 0 {
			return fmt.Sprintf("%s %dx%d", kind, req.Img.W, req.Img.H)
		}
		if req.Img.WMin > 0 || req.Img.HMin > 0 {
			return fmt.Sprintf("%s (мин. %dx%d)", kind, req.Img.WMin, req.Img.HMin)
		}
		return kind
	case req.Video != nil:
		return "video"
	case req.Data != nil:
		return fmt.Sprintf("data type=%d", req.Data.Type)
	default:
		return fmt.Sprintf("asset #%d", req.ID)
	}
}

// MinFloor is the higher of the auction floor and imp.bidfloor.
func MinFloor(a domain.Auction, imp openrtb2.Imp) float64 {
	floor := a.Floor
	if imp.BidFloor > floor {
		return imp.BidFloor
	}
	return floor
}

// CPMOK reports whether a campaign CPM clears minFloor.
func CPMOK(cpm, minFloor float64) bool {
	return cpm >= minFloor
}

// ExplainCPM explains a CPM drop below minFloor. Called only when tracing.
func ExplainCPM(cpm, minFloor float64) string {
	return fmt.Sprintf("Ставка кампании %.3f$ ниже минимальной ставки %.3f$", cpm, minFloor)
}

// CampaignLabel is the campaign title, or its id when the title is empty.
func CampaignLabel(c domain.Campaign) string {
	if c.Title != "" {
		return c.Title
	}
	return c.ID.String()
}

// BidPriceOf is the OpenRTB Bid.Price for the winner.
// A fixed-price auction pays the auction floor; otherwise the winner's CPM.
func BidPriceOf(a domain.Auction, winnerCPM float64) float64 {
	if a.FixedPrice {
		return a.Floor
	}
	return winnerCPM
}

// PickIndex chooses a random index in [0, n).
func PickIndex(n int) int {
	if n <= 1 {
		return 0
	}
	return rand.IntN(n)
}

// PickCreativeIndex selects one creative according to rotation and weights.
func PickCreativeIndex(rotation domain.Rotation, weights []int32) int {
	if len(weights) <= 1 {
		return 0
	}
	if rotation == domain.RotationWeight {
		var total int64
		for _, w := range weights {
			if w < 1 {
				w = 1
			}
			total += int64(w)
		}
		if total > 0 {
			roll := rand.Int64N(total)
			var acc int64
			for i, w := range weights {
				if w < 1 {
					w = 1
				}
				acc += int64(w)
				if roll < acc {
					return i
				}
			}
		}
	}
	return rand.IntN(len(weights))
}

func containsFold(list []string, target string) bool {
	for _, item := range list {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func anyIntersectFold(a, b []string) bool {
	for _, x := range a {
		if containsFold(b, x) {
			return true
		}
	}
	return false
}
