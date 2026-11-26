package cluster

import (
	"context"
	"strings"
	"sync"
	"time"

	"ad-network/demand/internal/domain"
	nsevent "ad-network/demand/internal/infra/eventbus"
	kitevent "github.com/mosimosi228/kit/eventbus"
)

const (
	entityNode        = "node"
	metaAdvertise     = "advertise"
	peerTTL           = 45 * time.Second
	peerAnnounceEvery = 15 * time.Second
)

type peerRow struct {
	url  string
	seen time.Time
}

var (
	peerMu sync.Mutex
	peers  = map[string]peerRow{}
)

// RememberPeer запоминает advertise соседа.
func RememberPeer(name, advertise string) {
	name = strings.TrimSpace(name)
	advertise = strings.TrimRight(strings.TrimSpace(advertise), "/")
	if name == "" || advertise == "" {
		return
	}
	peerMu.Lock()
	peers[name] = peerRow{url: advertise, seen: time.Now()}
	peerMu.Unlock()
}

// ForgetPeer снимает соседа.
func ForgetPeer(name string) {
	peerMu.Lock()
	delete(peers, name)
	peerMu.Unlock()
}

// PeerURLs — живые advertise других нод.
func PeerURLs() []string {
	now := time.Now()
	peerMu.Lock()
	defer peerMu.Unlock()
	out := make([]string, 0, len(peers))
	for name, row := range peers {
		if now.Sub(row.seen) > peerTTL {
			delete(peers, name)
			continue
		}
		if row.url != "" {
			out = append(out, row.url)
		}
	}
	return out
}

// BindPeers слушает join/leave нод. В catalogEntities node нет.
func BindPeers(remote nsevent.Bus, self, advertise string) {
	if remote == nil {
		return
	}
	remote.RegisterHandler(entityNode, func(msg kitevent.Message) {
		from := fromOf(msg)
		if from == "" || from == self {
			return
		}
		op, _ := msg.Meta["op"].(string)
		if op == "leave" {
			ForgetPeer(from)
			return
		}
		url, _ := msg.Meta[metaAdvertise].(string)
		RememberPeer(from, url)
	})
	Announce(remote, self, advertise, "join")
}

// Announce шлёт join или leave без тела ставки.
func Announce(remote nsevent.Bus, self, advertise, op string) {
	if remote == nil || self == "" {
		return
	}
	_ = remote.Publish(context.Background(), kitevent.Message{
		Entity:   entityNode,
		EntityID: self,
		Meta: map[string]any{
			domain.MetaFrom: self,
			"op":            op,
			metaAdvertise:   strings.TrimRight(advertise, "/"),
		},
	})
}

// KeepPeers периодически объявляет join, пока ctx жив.
func KeepPeers(ctx context.Context, remote nsevent.Bus, self, advertise string) {
	if remote == nil || self == "" || strings.TrimSpace(advertise) == "" {
		return
	}
	tick := time.NewTicker(peerAnnounceEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			Announce(remote, self, advertise, "leave")
			return
		case <-tick.C:
			Announce(remote, self, advertise, "join")
		}
	}
}
