package eventbus

import (
	"context"
	"testing"

	kitevent "github.com/mosimosi228/kit/eventbus"
)

func TestNopPublish(t *testing.T) {
	if err := Nop().Publish(context.Background(), kitevent.Message{Entity: "auction"}); err != nil {
		t.Fatal(err)
	}
}

func TestMeshDeliversToAllMembers(t *testing.T) {
	mesh := NewMesh()
	a := mesh.Node("a")
	b := mesh.Node("b")
	var got []string
	a.RegisterHandler("auction", func(kitevent.Message) { got = append(got, "a") })
	b.RegisterHandler("auction", func(kitevent.Message) { got = append(got, "b") })
	if err := a.Publish(context.Background(), kitevent.Message{Entity: "auction"}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %v — общее имя durable в JetStream отдало бы событие одному процессу", got)
	}
}
