package cluster

import (
	"context"
	"testing"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/targetdict"
	"ad-network/demand/internal/domain"
	infracache "ad-network/demand/internal/infra/cache"
	nsevent "ad-network/demand/internal/infra/eventbus"
	"github.com/google/uuid"
	kitevent "github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

func TestApplySkipsSelf(t *testing.T) {
	id := uuid.New()
	campaignstore.Replace(map[uint32]domain.Campaign{1: {BitID: 1, ID: id}})
	Apply("n1", kitevent.Message{
		Entity:   domain.EntityCampaign,
		EntityID: id,
		Meta:     map[string]any{domain.MetaFrom: "n1"},
	})
	if _, ok := campaignstore.Get(1); !ok {
		t.Fatal("self skip wiped store")
	}
}

func TestApplyPeerInvalidatesAuction(t *testing.T) {
	infracache.Init()
	id := uuid.New()
	loaded := 0
	load := func() (domain.Auction, error) {
		loaded++
		return domain.Auction{ID: id}, nil
	}
	if _, err := infracache.Auction(id, load); err != nil {
		t.Fatal(err)
	}
	Apply("peer", kitevent.Message{
		Entity:   domain.EntityAuction,
		EntityID: id,
		Meta:     map[string]any{domain.MetaFrom: "writer"},
	})
	if _, err := infracache.Auction(id, load); err != nil {
		t.Fatal(err)
	}
	if loaded != 2 {
		t.Fatalf("loaded %d want 2", loaded)
	}
}

func TestApplyPeerForgetsTargetDict(t *testing.T) {
	const key = "Chrome (Browser)"
	targetdict.Seed("client", key, 9)
	t.Cleanup(func() { targetdict.Forget("client", key) })
	Apply("peer", kitevent.Message{
		Entity:   domain.EntityTargetDict,
		EntityID: "client\x00" + key,
		Meta:     map[string]any{domain.MetaFrom: "writer"},
	})
	if targetdict.Held("client", key) {
		t.Fatal("peer left the key")
	}
}

func TestApplySelfKeepsTargetDict(t *testing.T) {
	const key = "Chrome (App)"
	targetdict.Seed("client", key, 4)
	t.Cleanup(func() { targetdict.Forget("client", key) })
	Apply("n1", kitevent.Message{
		Entity:   domain.EntityTargetDict,
		EntityID: "client\x00" + key,
		Meta:     map[string]any{domain.MetaFrom: "n1"},
	})
	if !targetdict.Held("client", key) {
		t.Fatal("self cleared the key")
	}
}

func TestApplyPeerInvalidatesSource(t *testing.T) {
	infracache.Init()
	infracache.RememberSource(domain.Source{SourceID: "ssp-1", Name: "old"})
	Apply("peer", kitevent.Message{
		Entity:   domain.EntitySource,
		EntityID: "ssp-1",
		Meta:     map[string]any{domain.MetaFrom: "writer"},
	})
	if _, ok := infracache.PeekSource("ssp-1"); ok {
		t.Fatal("source still cached")
	}
}

func TestBindFanoutReachesPeer(t *testing.T) {
	infracache.Init()
	id := uuid.New()
	loaded := 0
	load := func() (domain.Auction, error) {
		loaded++
		return domain.Auction{ID: id}, nil
	}
	if _, err := infracache.Auction(id, load); err != nil {
		t.Fatal(err)
	}

	mesh := nsevent.NewMesh()
	writer := mesh.Node("w")
	peer := mesh.Node("p")
	localW := eventbuslocal.Open(eventbuslocal.Options{})
	localP := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() {
		_ = localW.Close()
		_ = localP.Close()
	})
	Bind(localW, writer, "w")
	Bind(localP, peer, "p")

	localW.Fanout(kitevent.Message{Entity: domain.EntityAuction, EntityID: id})
	if _, err := infracache.Auction(id, load); err != nil {
		t.Fatal(err)
	}
	if loaded != 2 {
		t.Fatalf("peer did not drop auction cache loaded=%d", loaded)
	}
}

func TestCatalogOmitsStat(t *testing.T) {
	for _, entity := range catalogEntities {
		if entity == domain.EntityStat {
			t.Fatal("stat on nats")
		}
		if entity == entityNode {
			t.Fatal("node in catalog")
		}
	}
}

func TestBindDoesNotForwardStat(t *testing.T) {
	mesh := nsevent.NewMesh()
	writer := mesh.Node("w")
	peer := mesh.Node("p")
	localW := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() { _ = localW.Close() })
	Bind(localW, writer, "w")
	var got int
	peer.RegisterHandler(domain.EntityStat, func(kitevent.Message) { got++ })
	localW.Fanout(kitevent.Message{Entity: domain.EntityStat, EntityID: "r1", Meta: map[string]any{"event": "bid"}})
	if got != 0 {
		t.Fatal("stat went to nats")
	}
}

func TestNopPublish(t *testing.T) {
	if err := nsevent.Nop().Publish(context.Background(), kitevent.Message{Entity: domain.EntityAuction}); err != nil {
		t.Fatal(err)
	}
}

func TestIDParse(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	if idUUID(id) != id || idUUID(id.String()) != id {
		t.Fatal("uuid")
	}
	if idString("ssp") != "ssp" || idString(id) != id.String() {
		t.Fatal("string")
	}
}
