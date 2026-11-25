package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeCfg(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBudgetDefaults(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
`)
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Budget.Shards != 0 || cfg.Budget.LossTTL != "5s" || cfg.Budget.WinTTL != "30m" || cfg.Budget.Tick != "1s" || cfg.Budget.DayTimezone != "Europe/Moscow" {
		t.Fatalf("%+v", cfg.Budget)
	}
}

func TestBudgetUnknownField(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  nope: 1
`)
	if _, err := Load(p); err == nil {
		t.Fatal("unknown field")
	}
}

func TestDistFileLoads(t *testing.T) {
	p := filepath.Join("..", "..", "config.yaml.dist")
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen == "" || cfg.Postgres.DSN == "" {
		t.Fatalf("dist %+v", cfg)
	}
	if cfg.Budget.Shards != 16 || cfg.Budget.LossTTL != "5s" || cfg.Budget.WinTTL != "30m" || cfg.Budget.Tick != "1s" || cfg.Budget.DayTimezone != "Europe/Moscow" {
		t.Fatalf("budget %+v", cfg.Budget)
	}
}

func TestBudgetBadTTL(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  loss_ttl: yesterday
`)
	if _, err := Load(p); err == nil {
		t.Fatal("ttl")
	}
}
