package vastfetch

import (
	"net/url"
	"strings"
)

// IsUploadURL сообщает, что vast_url — загруженный ролик в /media/, а не VAST link.
func IsUploadURL(raw string) bool {
	text := strings.TrimSpace(raw)
	if text == "" {
		return false
	}
	path := text
	if u, err := url.Parse(text); err == nil && u.Path != "" {
		path = u.Path
	}
	path = strings.ToLower(path)
	if !strings.Contains(path, "/media/") {
		return false
	}
	return strings.HasSuffix(path, ".mp4") || strings.HasSuffix(path, ".webm")
}
