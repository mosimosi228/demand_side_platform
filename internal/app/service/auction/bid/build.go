package bid

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/media"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func bidImpID(req *openrtb2.BidRequest) string {
	if req == nil || len(req.Imp) == 0 {
		return ""
	}
	return req.Imp[0].ID
}

func reqID(req *openrtb2.BidRequest) string {
	if req == nil {
		return ""
	}
	return req.ID
}

func noticesOf(req *openrtb2.BidRequest, bidID string, creativeID uuid.UUID, preview bool) budget.Notices {
	if preview || bidID == "" {
		return budget.Notices{}
	}
	return budget.NoticesOf(req, budget.Key{ID: bidID}, creativeID)
}

func landingOf(redirect, target string) string {
	if redirect != "" {
		return redirect
	}
	return target
}

func pixel(src string) string {
	if src == "" {
		return ""
	}
	return fmt.Sprintf(`<img src="%s" width="1" height="1" alt="" style="display:none;border:0;"/>`, html.EscapeString(src))
}

// BuildDisplayResponse собирает OpenRTB 2.6 BidResponse для display-креатива.
func BuildDisplayResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.DisplayCreative, price float64, bidID string, preview bool) *openrtb2.BidResponse {
	n := noticesOf(req, bidID, creative.ID, preview)
	base := budget.PublicBaseOf(req)
	adm := buildDisplayAdM(creative, base, n, req, price, campaign.Payment)
	return wrapResponse(req, campaign, bidID, n, openrtb2.Bid{
		ImpID:   bidImpID(req),
		Price:   price,
		AdM:     adm,
		ADomain: creative.Adomain,
		CID:     campaign.ID.String(),
		CrID:    creative.ID.String(),
		W:       int64(creative.Width),
		H:       int64(creative.Height),
		MType:   openrtb2.MarkupBanner,
	})
}

func buildDisplayAdM(c domain.DisplayCreative, base string, n budget.Notices, req *openrtb2.BidRequest, price float64, pay domain.Payment) string {
	var b strings.Builder
	if c.IframeURL != "" {
		fmt.Fprintf(&b,
			`<iframe src="%s" width="%d" height="%d" frameborder="0" scrolling="no" style="border:0;width:%dpx;height:%dpx;"></iframe>`,
			html.EscapeString(budget.AbsMedia(base, c.IframeURL)), c.Width, c.Height, c.Width, c.Height,
		)
	} else {
		click := n.Click
		if click == "" {
			click = Expand(landingOf(c.RedirectURL, c.TargetURL), req, price, pay)
		}
		fmt.Fprintf(&b,
			`<a href="%s" target="_blank" rel="noopener noreferrer"><img src="%s" width="%d" height="%d" alt="%s" style="display:block;border:0;width:%dpx;height:%dpx;"/></a>`,
			html.EscapeString(click),
			html.EscapeString(budget.AbsMedia(base, c.ImageURL)),
			c.Width, c.Height,
			html.EscapeString(c.Alt),
			c.Width, c.Height,
		)
	}
	b.WriteString(pixel(n.Show))
	for _, px := range parsePixels(c.Pixels) {
		fmt.Fprintf(&b, `<img src="%s" width="1" height="1" alt="" style="display:none;border:0;"/>`, html.EscapeString(Expand(px, req, price, pay)))
	}
	return b.String()
}

// BuildVideoResponse собирает OpenRTB 2.6 BidResponse с VAST 3.0 XML для video-креатива.
func BuildVideoResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.VideoCreative, price float64, bidID string, preview bool) *openrtb2.BidResponse {
	n := noticesOf(req, bidID, creative.ID, preview)
	base := budget.PublicBaseOf(req)
	adm := buildVideoVAST(creative, base, n, req, price, campaign.Payment)
	return wrapResponse(req, campaign, bidID, n, openrtb2.Bid{
		ImpID:   bidImpID(req),
		Price:   price,
		AdM:     adm,
		ADomain: creative.Adomain,
		CID:     campaign.ID.String(),
		CrID:    creative.ID.String(),
		W:       int64(creative.Width),
		H:       int64(creative.Height),
		MType:   openrtb2.MarkupVideo,
	})
}

func buildVideoVAST(c domain.VideoCreative, base string, n budget.Notices, req *openrtb2.BidRequest, price float64, pay domain.Payment) string {
	land := Expand(landingOf(c.RedirectURL, c.TargetURL), req, price, pay)
	isVastWrapper := !isUploadVideo(c.VastURL)

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<VAST version="3.0">`)
	fmt.Fprintf(&b, `<Ad id="%s">`, html.EscapeString(c.ID.String()))

	if isVastWrapper {
		b.WriteString(`<Wrapper>`)
		b.WriteString(`<AdSystem>DSP</AdSystem>`)
		fmt.Fprintf(&b, `<VASTAdTagURI><![CDATA[%s]]></VASTAdTagURI>`, c.VastURL)
		if n.Show != "" {
			fmt.Fprintf(&b, `<Impression><![CDATA[%s]]></Impression>`, n.Show)
		}
		for _, px := range parsePixels(c.Pixels) {
			fmt.Fprintf(&b, `<Impression><![CDATA[%s]]></Impression>`, Expand(px, req, price, pay))
		}
		if n.ClickPing != "" {
			b.WriteString(`<Creatives><Creative><Linear>`)
			fmt.Fprintf(&b, `<VideoClicks><ClickTracking><![CDATA[%s]]></ClickTracking></VideoClicks>`, n.ClickPing)
			b.WriteString(`</Linear></Creative></Creatives>`)
		}
		b.WriteString(`</Wrapper>`)
	} else {
		b.WriteString(`<InLine>`)
		b.WriteString(`<AdSystem>DSP</AdSystem>`)
		fmt.Fprintf(&b, `<AdTitle>%s</AdTitle>`, html.EscapeString(c.ID.String()))
		if n.Show != "" {
			fmt.Fprintf(&b, `<Impression><![CDATA[%s]]></Impression>`, n.Show)
		}
		for _, px := range parsePixels(c.Pixels) {
			fmt.Fprintf(&b, `<Impression><![CDATA[%s]]></Impression>`, Expand(px, req, price, pay))
		}
		b.WriteString(`<Creatives><Creative>`)
		if c.SkipAfter > 0 {
			fmt.Fprintf(&b, `<Linear skipoffset="%s">`, formatVASTDuration(c.SkipAfter))
		} else {
			b.WriteString(`<Linear>`)
		}
		dur := c.Duration
		if dur <= 0 {
			dur = 15
		}
		fmt.Fprintf(&b, `<Duration>%s</Duration>`, formatVASTDuration(dur))
		click := n.Click
		if click == "" {
			click = land
		}
		if click != "" {
			fmt.Fprintf(&b, `<VideoClicks><ClickThrough><![CDATA[%s]]></ClickThrough></VideoClicks>`, click)
		}
		mime := "video/mp4"
		if len(c.Mimes) > 0 && c.Mimes[0] != "" {
			mime = c.Mimes[0]
		}
		w := c.Width
		if w <= 0 {
			w = 640
		}
		h := c.Height
		if h <= 0 {
			h = 360
		}
		fmt.Fprintf(&b,
			`<MediaFiles><MediaFile delivery="progressive" type="%s" width="%d" height="%d"><![CDATA[%s]]></MediaFile></MediaFiles>`,
			html.EscapeString(mime), w, h, budget.AbsMedia(base, c.VastURL),
		)
		b.WriteString(`</Linear></Creative></Creatives>`)
		b.WriteString(`</InLine>`)
	}

	b.WriteString(`</Ad></VAST>`)
	return b.String()
}

func isUploadVideo(raw string) bool {
	return media.IsUploadVideo(raw)
}

func formatVASTDuration(seconds int32) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// BuildNativeResponse собирает OpenRTB 2.6 BidResponse с OpenRTB Native 1.2 JSON в AdM.
func BuildNativeResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.NativeCreative, nativeReq *NativeRequest, price float64, bidID string, preview bool) *openrtb2.BidResponse {
	n := noticesOf(req, bidID, creative.ID, preview)
	base := budget.PublicBaseOf(req)
	adm := buildNativeAdM(creative, nativeReq, base, n, req, price, campaign.Payment)
	return wrapResponse(req, campaign, bidID, n, openrtb2.Bid{
		ImpID:   bidImpID(req),
		Price:   price,
		AdM:     adm,
		ADomain: creative.Adomain,
		CID:     campaign.ID.String(),
		CrID:    creative.ID.String(),
		MType:   openrtb2.MarkupNative,
	})
}

func buildNativeAdM(c domain.NativeCreative, nativeReq *NativeRequest, base string, n budget.Notices, req *openrtb2.BidRequest, price float64, pay domain.Payment) string {
	type nativeRespAsset struct {
		ID       int64 `json:"id"`
		Required int8  `json:"required,omitempty"`
		Title    *struct {
			Text string `json:"text"`
		} `json:"title,omitempty"`
		Img *struct {
			Type int32  `json:"type,omitempty"`
			URL  string `json:"url"`
			W    int32  `json:"w,omitempty"`
			H    int32  `json:"h,omitempty"`
		} `json:"img,omitempty"`
		Video *struct {
			VASTTag string `json:"vasttag"`
		} `json:"video,omitempty"`
		Data *struct {
			Type  int32  `json:"type,omitempty"`
			Value string `json:"value"`
		} `json:"data,omitempty"`
	}

	toNode := func(id int64, required bool, a domain.NativeAsset) nativeRespAsset {
		node := nativeRespAsset{ID: id}
		if required {
			node.Required = 1
		}
		switch a.Kind {
		case domain.NativeTitle:
			node.Title = &struct {
				Text string `json:"text"`
			}{Text: a.Text}
		case domain.NativeIcon, domain.NativeImage:
			imgType := a.Code
			if imgType == 0 {
				if a.Kind == domain.NativeIcon {
					imgType = 1
				} else {
					imgType = 3
				}
			}
			node.Img = &struct {
				Type int32  `json:"type,omitempty"`
				URL  string `json:"url"`
				W    int32  `json:"w,omitempty"`
				H    int32  `json:"h,omitempty"`
			}{Type: imgType, URL: budget.AbsMedia(base, a.ImageURL), W: a.Width, H: a.Height}
		case domain.NativeVideo:
			node.Video = &struct {
				VASTTag string `json:"vasttag"`
			}{VASTTag: budget.AbsMedia(base, a.VastURL)}
		default:
			val := a.Text
			if val == "" {
				val = a.Number
			}
			node.Data = &struct {
				Type  int32  `json:"type,omitempty"`
				Value string `json:"value"`
			}{Type: a.Code, Value: val}
		}
		return node
	}

	var respAssets []nativeRespAsset
	usedIdx := make(map[int]bool)
	var maxID int64

	if nativeReq != nil && len(nativeReq.Assets) > 0 {
		for _, reqAsset := range nativeReq.Assets {
			if reqAsset.ID > maxID {
				maxID = reqAsset.ID
			}
			for i, a := range c.Assets {
				if usedIdx[i] {
					continue
				}
				if _, ok := matchNativeAsset([]domain.NativeAsset{a}, reqAsset); ok {
					usedIdx[i] = true
					respAssets = append(respAssets, toNode(reqAsset.ID, reqAsset.Required == 1 || a.Required, a))
					break
				}
			}
		}
		for i, a := range c.Assets {
			if usedIdx[i] || !a.Required {
				continue
			}
			maxID++
			usedIdx[i] = true
			respAssets = append(respAssets, toNode(maxID, true, a))
		}
	} else {
		for i, a := range c.Assets {
			respAssets = append(respAssets, toNode(int64(i+1), a.Required, a))
		}
	}

	linkURL := n.Click
	if linkURL == "" {
		linkURL = Expand(landingOf(c.LinkURL, c.TargetURL), req, price, pay)
	}
	var trackersOut []string
	if c.ClickTrackers != nil {
		trackersOut = make([]string, len(c.ClickTrackers))
		for i, item := range c.ClickTrackers {
			trackersOut[i] = Expand(item, req, price, pay)
		}
	}
	ver := c.Version
	if ver == "" {
		ver = "1.2"
	}

	body := map[string]any{
		"ver":    ver,
		"assets": respAssets,
		"link": map[string]any{
			"url":           linkURL,
			"clicktrackers": trackersOut,
		},
	}

	trackers := make([]map[string]any, 0, len(c.Trackers)+1)
	if n.Show != "" {
		trackers = append(trackers, map[string]any{
			"event":  1,
			"method": 1,
			"url":    n.Show,
		})
	}
	for _, t := range c.Trackers {
		trackers = append(trackers, map[string]any{
			"event":  t.Event,
			"method": t.Method,
			"url":    Expand(t.URL, req, price, pay),
		})
	}
	if len(trackers) > 0 {
		body["eventtrackers"] = trackers
	}

	raw, _ := json.Marshal(map[string]any{"native": body})
	return string(raw)
}

// BuildURLResponse собирает OpenRTB 2.6 BidResponse для URL-креатива (pop/redirect).
func BuildURLResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.URLCreative, price float64, bidID string, preview bool) *openrtb2.BidResponse {
	n := noticesOf(req, bidID, creative.ID, preview)
	dest := n.Direct
	if dest == "" {
		dest = Expand(landingOf(creative.RedirectURL, creative.TargetURL), req, price, campaign.Payment)
	}
	tab := "redirect_302"
	if creative.Tab == domain.TabIntermediatePage {
		tab = "intermediate_page"
	}
	ext, _ := json.Marshal(map[string]string{
		"tab_behavior": tab,
		"target_url":   Expand(creative.TargetURL, req, price, campaign.Payment),
	})
	return wrapResponse(req, campaign, bidID, n, openrtb2.Bid{
		ImpID:   bidImpID(req),
		Price:   price,
		AdM:     dest,
		ADomain: creative.Adomain,
		CID:     campaign.ID.String(),
		CrID:    creative.ID.String(),
		Ext:     ext,
	})
}

func wrapResponse(req *openrtb2.BidRequest, campaign domain.Campaign, bidID string, n budget.Notices, bid openrtb2.Bid) *openrtb2.BidResponse {
	if bidID != "" {
		bid.ID = bidID
	}
	if n.Win != "" {
		bid.NURL = n.Win
		bid.LURL = n.Loss
	}
	seat := ""
	if campaign.OwnerID != uuid.Nil {
		seat = campaign.OwnerID.String()
	}
	return &openrtb2.BidResponse{
		ID:  reqID(req),
		Cur: "USD",
		SeatBid: []openrtb2.SeatBid{
			{
				Seat: seat,
				Bid:  []openrtb2.Bid{bid},
			},
		},
	}
}

func parsePixels(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		out := make([]string, 0, len(list))
		for _, item := range list {
			if s := strings.TrimSpace(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
