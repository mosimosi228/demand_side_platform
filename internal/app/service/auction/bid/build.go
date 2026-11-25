package bid

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// BuildDisplayResponse собирает OpenRTB 2.6 BidResponse для display-креатива.
func BuildDisplayResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.DisplayCreative, price float64) *openrtb2.BidResponse {
	adm := buildDisplayAdM(creative)
	return wrapResponse(req, campaign, creative.Creative, openrtb2.Bid{
		ID:      uuid.NewString(),
		ImpID:   req.Imp[0].ID,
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

func buildDisplayAdM(c domain.DisplayCreative) string {
	var b strings.Builder
	if c.IframeURL != "" {
		fmt.Fprintf(&b,
			`<iframe src="%s" width="%d" height="%d" frameborder="0" scrolling="no" style="border:0;width:%dpx;height:%dpx;"></iframe>`,
			html.EscapeString(c.IframeURL), c.Width, c.Height, c.Width, c.Height,
		)
	} else {
		click := c.RedirectURL
		if click == "" {
			click = c.TargetURL
		}
		fmt.Fprintf(&b,
			`<a href="%s" target="_blank" rel="noopener noreferrer"><img src="%s" width="%d" height="%d" alt="%s" style="display:block;border:0;width:%dpx;height:%dpx;"/></a>`,
			html.EscapeString(click),
			html.EscapeString(c.ImageURL),
			c.Width, c.Height,
			html.EscapeString(c.Alt),
			c.Width, c.Height,
		)
	}
	for _, px := range parsePixels(c.Pixels) {
		fmt.Fprintf(&b, `<img src="%s" width="1" height="1" alt="" style="display:none;border:0;"/>`, html.EscapeString(px))
	}
	return b.String()
}

// BuildVideoResponse собирает OpenRTB 2.6 BidResponse с VAST 3.0 XML для video-креатива.
func BuildVideoResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.VideoCreative, price float64) *openrtb2.BidResponse {
	adm := buildVideoVAST(creative)
	return wrapResponse(req, campaign, creative.Creative, openrtb2.Bid{
		ID:      uuid.NewString(),
		ImpID:   req.Imp[0].ID,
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

func buildVideoVAST(c domain.VideoCreative) string {
	click := c.RedirectURL
	if click == "" {
		click = c.TargetURL
	}
	isVastWrapper := !isUploadVideo(c.VastURL)

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString(`<VAST version="3.0">`)
	fmt.Fprintf(&b, `<Ad id="%s">`, html.EscapeString(c.ID.String()))

	if isVastWrapper {
		b.WriteString(`<Wrapper>`)
		b.WriteString(`<AdSystem>DSP</AdSystem>`)
		fmt.Fprintf(&b, `<VASTAdTagURI><![CDATA[%s]]></VASTAdTagURI>`, c.VastURL)
		for _, px := range parsePixels(c.Pixels) {
			fmt.Fprintf(&b, `<Impression><![CDATA[%s]]></Impression>`, px)
		}
		b.WriteString(`</Wrapper>`)
	} else {
		b.WriteString(`<InLine>`)
		b.WriteString(`<AdSystem>DSP</AdSystem>`)
		fmt.Fprintf(&b, `<AdTitle>%s</AdTitle>`, html.EscapeString(c.ID.String()))
		for _, px := range parsePixels(c.Pixels) {
			fmt.Fprintf(&b, `<Impression><![CDATA[%s]]></Impression>`, px)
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
			html.EscapeString(mime), w, h, c.VastURL,
		)
		b.WriteString(`</Linear></Creative></Creatives>`)
		b.WriteString(`</InLine>`)
	}

	b.WriteString(`</Ad></VAST>`)
	return b.String()
}

func isUploadVideo(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if !strings.Contains(lower, "/media/") {
		return false
	}
	return strings.Contains(lower, ".mp4") || strings.Contains(lower, ".webm")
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
func BuildNativeResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.NativeCreative, nativeReq *NativeRequest, price float64) *openrtb2.BidResponse {
	adm := buildNativeAdM(creative, nativeReq)
	return wrapResponse(req, campaign, creative.Creative, openrtb2.Bid{
		ID:      uuid.NewString(),
		ImpID:   req.Imp[0].ID,
		Price:   price,
		AdM:     adm,
		ADomain: creative.Adomain,
		CID:     campaign.ID.String(),
		CrID:    creative.ID.String(),
		MType:   openrtb2.MarkupNative,
	})
}

func buildNativeAdM(c domain.NativeCreative, nativeReq *NativeRequest) string {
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
			}{Type: imgType, URL: a.ImageURL, W: a.Width, H: a.Height}
		case domain.NativeVideo:
			node.Video = &struct {
				VASTTag string `json:"vasttag"`
			}{VASTTag: a.VastURL}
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
		// Добавить ассеты креатива с required (по F2), которые ещё не попали в ответ.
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

	linkURL := c.LinkURL
	if linkURL == "" {
		linkURL = c.TargetURL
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
			"clicktrackers": c.ClickTrackers,
		},
	}

	if len(c.Trackers) > 0 {
		trackers := make([]map[string]any, 0, len(c.Trackers))
		for _, t := range c.Trackers {
			trackers = append(trackers, map[string]any{
				"event":  t.Event,
				"method": t.Method,
				"url":    t.URL,
			})
		}
		body["eventtrackers"] = trackers
	}

	raw, _ := json.Marshal(map[string]any{"native": body})
	return string(raw)
}

// BuildURLResponse собирает OpenRTB 2.6 BidResponse для URL-креатива (pop/redirect).
func BuildURLResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.URLCreative, price float64) *openrtb2.BidResponse {
	dest := creative.RedirectURL
	if dest == "" {
		dest = creative.TargetURL
	}
	tab := "redirect_302"
	if creative.Tab == domain.TabIntermediatePage {
		tab = "intermediate_page"
	}
	ext, _ := json.Marshal(map[string]string{
		"tab_behavior": tab,
		"target_url":   creative.TargetURL,
	})
	return wrapResponse(req, campaign, creative.Creative, openrtb2.Bid{
		ID:      uuid.NewString(),
		ImpID:   req.Imp[0].ID,
		Price:   price,
		AdM:     dest,
		ADomain: creative.Adomain,
		CID:     campaign.ID.String(),
		CrID:    creative.ID.String(),
		Ext:     ext,
	})
}

func wrapResponse(req *openrtb2.BidRequest, campaign domain.Campaign, creative domain.Creative, bid openrtb2.Bid) *openrtb2.BidResponse {
	if key, ok := budget.KeyOf(req); ok {
		n := budget.NoticesOf(key, creative.ID)
		bid.NURL = n.Win
		bid.LURL = n.Loss
	}
	return &openrtb2.BidResponse{
		ID:  req.ID,
		Cur: "USD",
		SeatBid: []openrtb2.SeatBid{
			{
				Seat: campaign.ID.String(),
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
