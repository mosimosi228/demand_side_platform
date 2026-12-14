package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeCfg(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func origins() string {
	return `
budget:
  public: https://dsp.example
  advertise: http://127.0.0.1:2211
`
}

func TestBudgetDefaults(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Budget.Shards != 0 || cfg.Budget.LossTTL != "5s" || cfg.Budget.WinTTL != "30m" || cfg.Budget.Tick != "1s" || cfg.Budget.DayTimezone != "Europe/Moscow" {
		t.Fatalf("%+v", cfg.Budget)
	}
	if cfg.Budget.Public != "https://dsp.example" || cfg.Budget.Advertise != "http://127.0.0.1:2211" {
		t.Fatalf("origins %+v", cfg.Budget)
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
	if cfg.Budget.Public != "https://dsp.example" || cfg.Budget.Advertise != "http://127.0.0.1:2211" {
		t.Fatalf("origins %+v", cfg.Budget)
	}
	if cfg.CTR.Enabled || cfg.CTR.Every != "5m" || cfg.CTR.Interval != 5*time.Minute {
		t.Fatalf("ctr %+v", cfg.CTR)
	}
	if cfg.CDNConfigured() {
		t.Fatal("dist cdn")
	}
}

func TestBudgetPublicRequired(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  advertise: http://127.0.0.1:2211
`)
	if _, err := Load(p); err == nil {
		t.Fatal("public")
	}
}

func TestBudgetAdvertiseRequired(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  public: https://dsp.example
`)
	if _, err := Load(p); err == nil {
		t.Fatal("advertise")
	}
}

func TestBudgetOriginPathRejected(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  public: https://dsp.example/ads
  advertise: http://127.0.0.1:2211
`)
	if _, err := Load(p); err == nil {
		t.Fatal("path")
	}
}

func TestBudgetSameHostPortOK(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  public: https://dsp.example:443
  advertise: http://dsp.example:443
`)
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Budget.Public != "https://dsp.example:443" || cfg.Budget.Advertise != "http://dsp.example:443" {
		t.Fatalf("%+v", cfg.Budget)
	}
}

func TestNATSEmptyOK(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.NATS.URL != "" || cfg.NATS.Name != "" {
		t.Fatalf("%+v", cfg.NATS)
	}
}

func TestNATSURLRequiresName(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
nats:
  url: nats://127.0.0.1:4222
`+origins())
	if _, err := Load(p); err == nil {
		t.Fatal("name")
	}
}

func TestNATSURLAndName(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
nats:
  url: nats://127.0.0.1:4222
  name: node-1
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.NATS.URL != "nats://127.0.0.1:4222" || cfg.NATS.Name != "node-1" {
		t.Fatalf("%+v", cfg.NATS)
	}
}

func TestClickHouseEmptyOK(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ClickHouse.DSN != "" {
		t.Fatalf("%+v", cfg.ClickHouse)
	}
}

func TestClickHouseDSN(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
clickhouse:
  dsn: clickhouse://default:@127.0.0.1:9000/dsp
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ClickHouse.DSN != "clickhouse://default:@127.0.0.1:9000/dsp" {
		t.Fatalf("%q", cfg.ClickHouse.DSN)
	}
}

func TestCTRDefaults(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CTR.Enabled || cfg.CTR.Every != "5m" || cfg.CTR.Interval != 5*time.Minute {
		t.Fatalf("%+v", cfg.CTR)
	}
}

func TestCTREvery(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
ctr:
  enabled: true
  every: 10m
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CTR.Enabled || cfg.CTR.Every != "10m" || cfg.CTR.Interval != 10*time.Minute {
		t.Fatalf("%+v", cfg.CTR)
	}
}

func TestCTREveryInvalid(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
ctr:
  every: yesterday
`+origins())
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "ctr.every") {
		t.Fatal("every")
	}
}

func TestCTREveryZero(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
ctr:
  every: 0s
`+origins())
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "ctr.every") {
		t.Fatal("zero")
	}
}

func TestOAuthRedirectOptional(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
iam:
  oauth_redirect_uri: "http://127.0.0.1:5174/login/google"
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IAM.OAuthRedirectURI != "http://127.0.0.1:5174/login/google" {
		t.Fatalf("%q", cfg.IAM.OAuthRedirectURI)
	}
}

func TestOAuthRedirectRejectsQuery(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
iam:
  oauth_redirect_uri: "http://127.0.0.1:5174/login/google?code=1"
`+origins())
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "oauth_redirect_uri") {
		t.Fatal(err)
	}
}

func TestBudgetBadTTL(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
budget:
  loss_ttl: yesterday
  public: https://dsp.example
  advertise: http://127.0.0.1:2211
`)
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "loss_ttl") {
		t.Fatal("ttl")
	}
}

func TestMediaCDNEmpty(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CDNConfigured() {
		t.Fatal("empty cdn")
	}
}

func TestMediaCDNBoth(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
media:
  cdn:
    endpoint: https://s3.example.com
    bucket: creatives
    access_key: key
    secret_key: secret
    public_base: https://cdn.example.com
    secure: true
`+origins())
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CDNConfigured() {
		t.Fatal("cdn off")
	}
	if cfg.Media.CDN.Endpoint != "https://s3.example.com" || cfg.Media.CDN.Bucket != "creatives" || cfg.Media.CDN.PublicBase != "https://cdn.example.com" || !cfg.Media.CDN.Secure {
		t.Fatalf("%+v", cfg.Media.CDN)
	}
}

func TestMediaCDNEndpointOnly(t *testing.T) {
	p := writeCfg(t, `
listen: 127.0.0.1:1
postgres:
  dsn: postgres://x
media:
  cdn:
    endpoint: https://s3.example.com
`+origins())
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "endpoint и bucket") {
		t.Fatal(err)
	}
}
