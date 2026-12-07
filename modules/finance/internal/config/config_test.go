package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEmptyDurationsUseDefaults(t *testing.T) {
	p := writeFile(t, "flush:\n")
	cfg, err := Load(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Flush != time.Minute || cfg.Refill != time.Second || cfg.LeaseTTL != 2*time.Minute {
		t.Fatalf("%+v", cfg)
	}
	if cfg.Horizon != 5*time.Second || cfg.OutboxSync != 50*time.Millisecond {
		t.Fatalf("%+v", cfg)
	}
	if cfg.OutboxDir != defaultOutboxDir || cfg.Node != defaultNode {
		t.Fatalf("%+v", cfg)
	}
}

func TestNodeFromCaller(t *testing.T) {
	p := writeFile(t, "{}\n")
	cfg, err := Load(p, "dsp-a")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Node != "dsp-a" {
		t.Fatalf("node %s", cfg.Node)
	}
}

func TestBadDuration(t *testing.T) {
	p := writeFile(t, "lease_ttl: later\n")
	if _, err := Load(p, "n"); err == nil {
		t.Fatal("bad duration")
	}
}

func TestNegativeTTL(t *testing.T) {
	p := writeFile(t, "lease_ttl: -1s\n")
	if _, err := Load(p, "n"); err == nil {
		t.Fatal("negative ttl")
	}
}

func TestZeroFlush(t *testing.T) {
	p := writeFile(t, "flush: 0s\n")
	if _, err := Load(p, "n"); err == nil {
		t.Fatal("zero flush")
	}
}

func TestUnknownField(t *testing.T) {
	p := writeFile(t, "nope: 1\n")
	if _, err := Load(p, "n"); err == nil {
		t.Fatal("unknown field")
	}
}

func TestDistFile(t *testing.T) {
	cfg, err := Load(filepath.Join("..", "..", "config.yaml"), "node-1")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Flush != time.Minute || cfg.Node != "node-1" || cfg.OutboxDir != "data/finance-outbox" {
		t.Fatalf("%+v", cfg)
	}
}
