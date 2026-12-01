package remoteimage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxBytes = 4 << 20

// Fetch скачивает чужую картинку в память для превью. На диск она не пишется.
func Fetch(ctx context.Context, raw string) ([]byte, string, error) {
	return get(ctx, raw, maxBytes)
}

// MIME узнаёт тип картинки по заголовку или первым байтам, если в адресе нет расширения.
// Тело ответа не сохраняется.
func MIME(ctx context.Context, raw string) (string, error) {
	if err := ValidateURL(raw); err != nil {
		return "", err
	}
	resp, err := do(ctx, raw)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if media := mediaType(resp.Header.Get("Content-Type")); allowedImage(media) {
		return media, nil
	}
	buf := make([]byte, 512)
	n, _ := io.ReadFull(resp.Body, buf)
	if n == 0 || !allowedImage(http.DetectContentType(buf[:n])) {
		return "", fmt.Errorf("image url")
	}
	return http.DetectContentType(buf[:n]), nil
}

func get(ctx context.Context, raw string, limit int64) ([]byte, string, error) {
	if err := ValidateURL(raw); err != nil {
		return nil, "", err
	}
	resp, err := do(ctx, raw)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", fmt.Errorf("image url")
	}
	if len(body) == 0 || int64(len(body)) > limit {
		return nil, "", fmt.Errorf("image url")
	}
	contentType := imageContentType(resp.Header.Get("Content-Type"), body)
	if contentType == "" {
		return nil, "", fmt.Errorf("image url")
	}
	return body, contentType, nil
}

func do(ctx context.Context, raw string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, fmt.Errorf("image url")
	}
	req.Header.Set("User-Agent", "dsp-preview")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("image url")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("image url")
	}
	return resp, nil
}

func mediaType(header string) string {
	return strings.ToLower(strings.TrimSpace(strings.Split(header, ";")[0]))
}

// ValidateURL пускает только публичный http(s) без логина в адресе.
func ValidateURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
		return fmt.Errorf("image url")
	}
	host := parsed.Hostname()
	if blockedName(host) {
		return fmt.Errorf("image url")
	}
	if ip := net.ParseIP(host); ip != nil && blockedIP(ip) {
		return fmt.Errorf("image url")
	}
	return nil
}

func imageContentType(header string, body []byte) string {
	media := mediaType(header)
	if allowedImage(media) {
		return media
	}
	if allowedImage(http.DetectContentType(body)) {
		return http.DetectContentType(body)
	}
	return ""
}

func allowedImage(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}

var client = &http.Client{
	Timeout: 8 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("redirect")
		}
		return ValidateURL(req.URL.String())
	},
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ip, err := publicIP(ctx, host)
			if err != nil {
				return nil, err
			}
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		},
	},
}

func publicIP(ctx context.Context, host string) (net.IP, error) {
	if blockedName(host) {
		return nil, errors.New("blocked host")
	}
	if ip := net.ParseIP(host); ip != nil {
		if blockedIP(ip) {
			return nil, errors.New("blocked host")
		}
		return ip, nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	for _, item := range ips {
		if !blockedIP(item.IP) {
			return item.IP, nil
		}
	}
	return nil, errors.New("blocked host")
}

func blockedName(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	return host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local")
}

func blockedIP(ip net.IP) bool {
	return ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}
