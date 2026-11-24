package vastfetch

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// Info — то, что достали из VAST: MIME, размер, длительность и маркер VPAID.
type Info struct {
	Mimes    []string
	Duration int32
	Width    int32
	Height   int32
	VPAID    bool
	NextURL  string
}

type mediaFile struct {
	Type         string
	Width        int32
	Height       int32
	APIFramework string
}

// Parse читает VAST XML. Если это Wrapper без MediaFile, NextURL — следующий тег.
func Parse(body []byte) (Info, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 || !bytes.Contains(bytes.ToUpper(body), []byte("<VAST")) {
		return Info{}, fmt.Errorf("это не VAST")
	}
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.Strict = false
	var info Info
	var files []mediaFile
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch strings.ToLower(se.Name.Local) {
		case "vastadtaguri":
			var uri string
			if err := dec.DecodeElement(&uri, &se); err != nil {
				return Info{}, fmt.Errorf("VASTAdTagURI")
			}
			info.NextURL = strings.TrimSpace(uri)
		case "duration":
			var raw string
			if err := dec.DecodeElement(&raw, &se); err != nil {
				return Info{}, fmt.Errorf("Duration")
			}
			if info.Duration == 0 {
				info.Duration = parseDuration(raw)
			}
		case "mediafile":
			var raw string
			if err := dec.DecodeElement(&raw, &se); err != nil {
				return Info{}, fmt.Errorf("MediaFile")
			}
			file := mediaFile{
				Type:         attr(se, "type"),
				APIFramework: attr(se, "apiFramework"),
				Width:        intAttr(se, "width"),
				Height:       intAttr(se, "height"),
			}
			files = append(files, file)
			if isVPAID(file.APIFramework, file.Type) {
				info.VPAID = true
			}
		}
	}
	info.Mimes = mimeList(files)
	info.Width, info.Height = sizeOf(files)
	if info.VPAID && len(info.Mimes) == 0 {
		info.Mimes = []string{"application/javascript"}
	}
	if len(info.Mimes) == 0 && info.NextURL == "" {
		return Info{}, fmt.Errorf("в VAST нет MediaFile")
	}
	return info, nil
}

func attr(se xml.StartElement, name string) string {
	for _, a := range se.Attr {
		if strings.EqualFold(a.Name.Local, name) {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}

func intAttr(se xml.StartElement, name string) int32 {
	raw := attr(se, name)
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
	}
	return int32(n)
}

func isVPAID(api, mime string) bool {
	if strings.Contains(strings.ToUpper(api), "VPAID") {
		return true
	}
	lower := strings.ToLower(mime)
	return lower == "application/javascript" || lower == "application/x-javascript" || lower == "application/x-shockwave-flash"
}

func mimeList(files []mediaFile) []string {
	seen := map[string]struct{}{}
	var video []string
	var other []string
	for _, file := range files {
		kind := strings.TrimSpace(file.Type)
		if kind == "" {
			continue
		}
		key := strings.ToLower(kind)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if strings.HasPrefix(key, "video/") {
			video = append(video, kind)
			continue
		}
		other = append(other, kind)
	}
	return append(video, other...)
}

func sizeOf(files []mediaFile) (int32, int32) {
	var fallbackW, fallbackH int32
	for _, file := range files {
		if file.Width <= 0 || file.Height <= 0 {
			continue
		}
		if fallbackW == 0 {
			fallbackW, fallbackH = file.Width, file.Height
		}
		if strings.HasPrefix(strings.ToLower(file.Type), "video/") {
			return file.Width, file.Height
		}
	}
	return fallbackW, fallbackH
}

func parseDuration(raw string) int32 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if n, err := strconv.Atoi(raw); err == nil && n > 0 {
		return int32(n)
	}
	parts := strings.Split(raw, ":")
	if len(parts) != 3 {
		return 0
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	sec := parts[2]
	if i := strings.IndexByte(sec, '.'); i >= 0 {
		sec = sec[:i]
	}
	s, errS := strconv.Atoi(sec)
	if errH != nil || errM != nil || errS != nil || h < 0 || m < 0 || s < 0 {
		return 0
	}
	total := h*3600 + m*60 + s
	if total <= 0 {
		return 0
	}
	return int32(total)
}
