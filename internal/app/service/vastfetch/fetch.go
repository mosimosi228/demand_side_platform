package vastfetch

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ad-network/demand/internal/domain"
)

const (
	maxBody      = 2 << 20
	maxHops      = 5
	maxRedirects = 3
)

// Fetcher качает VAST по URL. AllowPrivate только для тестов.
type Fetcher struct {
	Client       *http.Client
	Lookup       func(ctx context.Context, host string) ([]net.IP, error)
	AllowPrivate bool
}

// Default — продакшен-клиент: без частных адресов, короткий таймаут.
var Default = newFetcher()

func newFetcher() *Fetcher {
	f := &Fetcher{
		Lookup: func(ctx context.Context, host string) ([]net.IP, error) {
			return net.DefaultResolver.LookupIP(ctx, "ip", host)
		},
	}
	f.Client = &http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: f.checkRedirect,
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           f.dial,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          4,
			IdleConnTimeout:       10 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 5 * time.Second,
			DisableKeepAlives:     true,
		},
	}
	return f
}

// Load запрашивает VAST link и, если это Wrapper, идёт по цепочке до MediaFile.
func Load(ctx context.Context, raw string) (Info, error) {
	return Default.Load(ctx, raw)
}

// Load качает тег и достаёт MIME, размер, длительность и VPAID.
func (f *Fetcher) Load(ctx context.Context, raw string) (Info, error) {
	current := strings.TrimSpace(raw)
	if current == "" {
		return Info{}, fmt.Errorf("%w: VAST link", domain.ErrValidation)
	}
	if IsUploadURL(current) {
		return Info{}, fmt.Errorf("%w: это файл, не VAST link", domain.ErrValidation)
	}
	var last Info
	for hop := 0; hop < maxHops; hop++ {
		body, err := f.get(ctx, current)
		if err != nil {
			return Info{}, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
		}
		info, err := Parse(body)
		if err != nil {
			return Info{}, fmt.Errorf("%w: %s", domain.ErrValidation, err.Error())
		}
		last = info
		if len(info.Mimes) > 0 || info.VPAID {
			return info, nil
		}
		if info.NextURL == "" || info.NextURL == current {
			break
		}
		current = info.NextURL
	}
	if last.NextURL != "" && len(last.Mimes) == 0 {
		return Info{}, fmt.Errorf("%w: VAST Wrapper без MediaFile", domain.ErrValidation)
	}
	if len(last.Mimes) == 0 {
		return Info{}, fmt.Errorf("%w: в VAST нет MediaFile", domain.ErrValidation)
	}
	return last, nil
}

func (f *Fetcher) get(ctx context.Context, raw string) ([]byte, error) {
	u, err := f.parsePublic(raw)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/xml, text/xml, */*")
	res, err := f.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("VAST link не открылся")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("VAST link ответил %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать VAST")
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("VAST слишком большой")
	}
	return body, nil
}

func (f *Fetcher) parsePublic(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("некорректный VAST link")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("VAST link только http или https")
	}
	if err := f.guardHost(u.Hostname()); err != nil {
		return nil, err
	}
	return u, nil
}

func (f *Fetcher) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("слишком много редиректов")
	}
	if _, err := f.parsePublic(req.URL.String()); err != nil {
		return err
	}
	return nil
}

func (f *Fetcher) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if err := f.guardHost(host); err != nil {
		return nil, err
	}
	ips, err := f.lookup(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("VAST link не открылся")
	}
	var last error
	for _, ip := range ips {
		if err := f.checkIP(ip); err != nil {
			last = err
			continue
		}
		conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("VAST link без адреса")
	}
	return nil, last
}

func (f *Fetcher) lookup(ctx context.Context, host string) ([]net.IP, error) {
	if f.Lookup != nil {
		return f.Lookup(ctx, host)
	}
	return net.DefaultResolver.LookupIP(ctx, "ip", host)
}

func (f *Fetcher) guardHost(host string) error {
	host = strings.Trim(strings.ToLower(host), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return fmt.Errorf("VAST link на частный адрес")
	}
	if ip := net.ParseIP(host); ip != nil {
		return f.checkIP(ip)
	}
	return nil
}

func (f *Fetcher) checkIP(ip net.IP) error {
	if f.AllowPrivate {
		return nil
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return fmt.Errorf("VAST link на частный адрес")
	}
	return nil
}
