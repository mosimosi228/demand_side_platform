package bid

import (
	"encoding/json"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// NativeRequest is a lightweight OpenRTB Native 1.1/1.2 request subset needed for targeting, matching and response assembly.
type NativeRequest struct {
	Ver       string               `json:"ver,omitempty"`
	Context   int64                `json:"context,omitempty"`
	PlcmtType int64                `json:"plcmttype,omitempty"`
	Assets    []NativeRequestAsset `json:"assets,omitempty"`
}

// NativeRequestAsset is one requested asset inside NativeRequest.
type NativeRequestAsset struct {
	ID       int64               `json:"id"`
	Required int8                `json:"required,omitempty"`
	Title    *NativeRequestTitle `json:"title,omitempty"`
	Img      *NativeRequestImg   `json:"img,omitempty"`
	Video    *NativeRequestVideo `json:"video,omitempty"`
	Data     *NativeRequestData  `json:"data,omitempty"`
}

// NativeRequestTitle is a requested title asset.
type NativeRequestTitle struct {
	Len int `json:"len,omitempty"`
}

// NativeRequestImg is a requested image or icon asset.
type NativeRequestImg struct {
	Type  int32    `json:"type,omitempty"`
	W     int32    `json:"w,omitempty"`
	WMin  int32    `json:"wmin,omitempty"`
	H     int32    `json:"h,omitempty"`
	HMin  int32    `json:"hmin,omitempty"`
	MIMEs []string `json:"mimes,omitempty"`
}

// NativeRequestVideo is a requested native video asset.
type NativeRequestVideo struct {
	MIMEs       []string `json:"mimes,omitempty"`
	MinDuration int32    `json:"minduration,omitempty"`
	MaxDuration int32    `json:"maxduration,omitempty"`
}

// NativeRequestData is a requested data asset.
type NativeRequestData struct {
	Type int32 `json:"type"`
	Len  int   `json:"len,omitempty"`
}

// ParseNativeRequest parses imp[0].Native.Request (supports both wrapped {"native":{...}} and flat {...}).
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
