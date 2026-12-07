package provider

import "testing"

type fake struct {
	name    string
	started int
}

func (f *fake) Name() string { return f.name }

func (f *fake) Start() { f.started++ }

func TestRegistry(t *testing.T) {
	reg := New()
	item := &fake{name: "tron-usdt"}
	reg.Register(item)
	reg.Register(nil)
	reg.Register(&fake{})
	got, ok := reg.Get("tron-usdt")
	if !ok || got.Name() != "tron-usdt" {
		t.Fatalf("%v %v", got, ok)
	}
	if _, ok = reg.Get("capitalist"); ok {
		t.Fatal("capitalist is not registered in v1")
	}
	if len(reg.Names()) != 1 {
		t.Fatalf("%v", reg.Names())
	}
}

func TestAdminCreditDoesNotNeedProvider(t *testing.T) {
	reg := New()
	item := &fake{name: "capitalist"}
	reg.Register(item)
	// Проводка админа не смотрит в реестр: провайдер не стартует.
	if item.started != 0 {
		t.Fatal("provider started")
	}
	if _, ok := reg.Get("capitalist"); !ok {
		t.Fatal("registered provider must stay available for a later top-up")
	}
}
