package bid

import (
	"encoding/json"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// NativeRequest — урезанный OpenRTB Native 1.1/1.2 запрос для таргетинга, сверки и сборки ответа.
type NativeRequest struct {
	Ver       string               `json:"ver,omitempty"`
	Context   int64                `json:"context,omitempty"`
	PlcmtType int64                `json:"plcmttype,omitempty"`
	Pos       *int32               `json:"pos,omitempty"`
	Assets    []NativeRequestAsset `json:"assets,omitempty"`
}

// NativeRequestAsset — один запрошенный ассет внутри NativeRequest.
type NativeRequestAsset struct {
	ID       int64               `json:"id"`
	Required int8                `json:"required,omitempty"`
	Title    *NativeRequestTitle `json:"title,omitempty"`
	Img      *NativeRequestImg   `json:"img,omitempty"`
	Video    *NativeRequestVideo `json:"video,omitempty"`
	Data     *NativeRequestData  `json:"data,omitempty"`
}

// NativeRequestTitle — запрошенный title-ассет.
type NativeRequestTitle struct {
	Len int `json:"len,omitempty"`
}

// NativeRequestImg — запрошенный ассет картинки или иконки.
type NativeRequestImg struct {
	Type  int32    `json:"type,omitempty"`
	W     int32    `json:"w,omitempty"`
	WMin  int32    `json:"wmin,omitempty"`
	H     int32    `json:"h,omitempty"`
	HMin  int32    `json:"hmin,omitempty"`
	MIMEs []string `json:"mimes,omitempty"`
}

// NativeRequestVideo — запрошенный native video-ассет.
type NativeRequestVideo struct {
	MIMEs       []string `json:"mimes,omitempty"`
	MinDuration int32    `json:"minduration,omitempty"`
	MaxDuration int32    `json:"maxduration,omitempty"`
}

// NativeRequestData — запрошенный data-ассет.
type NativeRequestData struct {
	Type int32 `json:"type"`
	Len  int   `json:"len,omitempty"`
}

// ParseNativeRequest разбирает imp[0].Native.Request (и обёртку {"native":{...}}, и плоский {...}).
func ParseNativeRequest(req *openrtb2.BidRequest) *NativeRequest {
	if req == nil || len(req.Imp) == 0 || req.Imp[0].Native == nil || req.Imp[0].Native.Request == "" {
		return nil
	}
	raw := []byte(req.Imp[0].Native.Request)

	var wrapped struct {
		Native *NativeRequest `json:"native"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Native != nil {
		return wrapped.Native
	}

	var flat NativeRequest
	if err := json.Unmarshal(raw, &flat); err != nil {
		return nil
	}
	return &flat
}
