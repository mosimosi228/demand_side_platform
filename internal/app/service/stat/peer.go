package stat

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HTTPPeer спрашивает снимок у живых advertise соседей.
type HTTPPeer struct {
	Self   string
	List   func() []string
	Client *http.Client
}

// Fetch обходит соседей. Свой адрес пропускает.
func (p *HTTPPeer) Fetch(bidID string) (Snapshot, bool) {
	if p == nil || bidID == "" {
		return Snapshot{}, false
	}
	list := []string(nil)
	if p.List != nil {
		list = p.List()
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 400 * time.Millisecond}
	}
	self := strings.TrimRight(p.Self, "/")
	q := url.Values{"id": {bidID}}
	for _, addr := range list {
		addr = strings.TrimRight(addr, "/")
		if addr == "" || addr == self {
			continue
		}
		req, err := http.NewRequest(http.MethodGet, addr+"/internal/stat/snapshot?"+q.Encode(), nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			continue
		}
		var snap Snapshot
		err = json.NewDecoder(resp.Body).Decode(&snap)
		_ = resp.Body.Close()
		if err != nil || snap.BidID == "" {
			continue
		}
		return snap, true
	}
	return Snapshot{}, false
}
