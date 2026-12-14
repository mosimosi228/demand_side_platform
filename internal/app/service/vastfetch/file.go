package vastfetch

import "ad-network/demand/internal/app/service/media"

// IsUploadURL сообщает, что vast_url — загруженный ролик, а не VAST link.
func IsUploadURL(raw string) bool {
	return media.IsUploadVideo(raw)
}
