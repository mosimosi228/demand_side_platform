package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mosimosi228/kit/iam"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen     string     `yaml:"listen"`
	Log        Log        `yaml:"log"`
	Postgres   Postgres   `yaml:"postgres"`
	CORS       CORS       `yaml:"cors"`
	IAM        IAM        `yaml:"iam"`
	Budget     Budget     `yaml:"budget"`
	NATS       NATS       `yaml:"nats"`
	ClickHouse ClickHouse `yaml:"clickhouse"`
	CTR        CTR        `yaml:"ctr"`
	Media      Media      `yaml:"media"`
}

// NATS — кластерный сброс кэша. Пустой url: только локальный Fanout.
type NATS struct {
	URL  string `yaml:"url"`
	Name string `yaml:"name"`
}

// Budget — лимит кампании в этом процессе. Пустая секция поднимает дефолты TTL;
// public и advertise обязательны всегда.
type Budget struct {
	Shards      int    `yaml:"shards"`
	LossTTL     string `yaml:"loss_ttl"`
	WinTTL      string `yaml:"win_ttl"`
	Tick        string `yaml:"tick"`
	DayTimezone string `yaml:"day_timezone"`
	Public      string `yaml:"public"`
	Advertise   string `yaml:"advertise"`
}

// IAM — клиент kit/iam. Пять полей обязательны; без них процесс не стартует.
// OAuthRedirectURI пустой — кнопки Google нет.
type IAM struct {
	URL              string `yaml:"url"`
	ProjectID        string `yaml:"project_id"`
	OrgID            string `yaml:"org_id"`
	ClientID         string `yaml:"client_id"`
	ClientSecret     string `yaml:"client_secret"`
	OAuthRedirectURI string `yaml:"oauth_redirect_uri"`
}

type Log struct {
	Level string `yaml:"level"`
	Dir   string `yaml:"dir"`
	File  string `yaml:"file"`
}

type Postgres struct {
	DSN string `yaml:"dsn"`
}

// ClickHouse — склад статы. Пустой dsn: процесс стартует, ingest no-op.
type ClickHouse struct {
	DSN string `yaml:"dsn"`
}

// Media — хранилище загруженных креативов. Пустой cdn: файлы в data/uploads.
type Media struct {
	CDN CDN `yaml:"cdn"`
}

// CDN — S3-совместимый бакет. endpoint и bucket задаются вместе, иначе секция пустая.
type CDN struct {
	Endpoint   string `yaml:"endpoint"`
	Bucket     string `yaml:"bucket"`
	AccessKey  string `yaml:"access_key"`
	SecretKey  string `yaml:"secret_key"`
	PublicBase string `yaml:"public_base"`
	Secure     bool   `yaml:"secure"`
}

// CTR — фоновая запись сглаженного CTR креативов.
// Enabled true только на одной ноде, иначе процессы перезаписывают одну колонку.
type CTR struct {
	Enabled  bool          `yaml:"enabled"`
	Every    string        `yaml:"every"`
	Interval time.Duration `yaml:"-"`
}

// CORS перечисляет адреса страниц браузера, которым разрешено вызывать API.
type CORS struct {
	Origins []string `yaml:"origins"`
}

// Load читает YAML-конфиг по path.
func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: read: %w", err)
	}
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: decode: %w", err)
	}
	if cfg.Listen == "" {
		return Config{}, errors.New("config: listen is required")
	}
	if cfg.Postgres.DSN == "" {
		return Config{}, errors.New("config: postgres.dsn is required")
	}
	if cfg.Log.Level == "" {
		cfg.Log.Level = "info"
	}
	if cfg.Log.Dir == "" {
		cfg.Log.Dir = "logs"
	}
	if cfg.Log.File == "" {
		cfg.Log.File = "app.log"
	}
	if err := fillBudget(&cfg.Budget); err != nil {
		return Config{}, err
	}
	if err := fillNATS(&cfg.NATS); err != nil {
		return Config{}, err
	}
	if err := fillCTR(&cfg.CTR); err != nil {
		return Config{}, err
	}
	if err := fillMedia(&cfg.Media); err != nil {
		return Config{}, err
	}
	cfg.ClickHouse.DSN = strings.TrimSpace(cfg.ClickHouse.DSN)
	redirect, err := oauthRedirect(cfg.IAM.OAuthRedirectURI)
	if err != nil {
		return Config{}, err
	}
	cfg.IAM.OAuthRedirectURI = redirect
	origins, err := pageOrigins(cfg.CORS.Origins)
	if err != nil {
		return Config{}, err
	}
	cfg.CORS.Origins = origins
	return cfg, nil
}

// IamConfig собирает конфиг клиента kit IAM. GetUser шлёт client credentials, поэтому каждое поле обязательно.
func (c Config) IamConfig() (iam.Config, error) {
	missing := make([]string, 0)
	for _, field := range []struct{ name, value string }{
		{"iam.url", c.IAM.URL},
		{"iam.project_id", c.IAM.ProjectID},
		{"iam.org_id", c.IAM.OrgID},
		{"iam.client_id", c.IAM.ClientID},
		{"iam.client_secret", c.IAM.ClientSecret},
	} {
		if strings.TrimSpace(field.value) == "" {
			missing = append(missing, field.name)
		}
	}
	if len(missing) > 0 {
		return iam.Config{}, errors.New("config: iam missing " + strings.Join(missing, ", "))
	}
	return iam.Config{
		BaseURL:      c.IAM.URL,
		ProjectID:    c.IAM.ProjectID,
		OrgID:        c.IAM.OrgID,
		ClientID:     c.IAM.ClientID,
		ClientSecret: c.IAM.ClientSecret,
	}, nil
}

func fillBudget(b *Budget) error {
	if b.Shards < 0 {
		return errors.New("config: budget.shards must be >= 0")
	}
	if b.LossTTL == "" {
		b.LossTTL = "5s"
	}
	if _, err := time.ParseDuration(b.LossTTL); err != nil {
		return fmt.Errorf("config: budget.loss_ttl: %w", err)
	}
	if b.WinTTL == "" {
		b.WinTTL = "30m"
	}
	if _, err := time.ParseDuration(b.WinTTL); err != nil {
		return fmt.Errorf("config: budget.win_ttl: %w", err)
	}
	if b.Tick == "" {
		b.Tick = "1s"
	}
	if _, err := time.ParseDuration(b.Tick); err != nil {
		return fmt.Errorf("config: budget.tick: %w", err)
	}
	if b.DayTimezone == "" {
		b.DayTimezone = "Europe/Moscow"
	}
	if _, err := time.LoadLocation(b.DayTimezone); err != nil {
		return fmt.Errorf("config: budget.day_timezone: %w", err)
	}
	public, err := budgetOrigin(b.Public, "budget.public")
	if err != nil {
		return err
	}
	advertise, err := budgetOrigin(b.Advertise, "budget.advertise")
	if err != nil {
		return err
	}
	b.Public = public
	b.Advertise = advertise
	return nil
}

func budgetOrigin(raw, field string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("config: " + field + " is required")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("config: %s %q", field, raw)
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil || u.Fragment != "" {
		return "", fmt.Errorf("config: %s %q", field, raw)
	}
	return u.Scheme + "://" + u.Host, nil
}

func fillCTR(c *CTR) error {
	c.Every = strings.TrimSpace(c.Every)
	if c.Every == "" {
		c.Every = "5m"
	}
	d, err := time.ParseDuration(c.Every)
	if err != nil {
		return fmt.Errorf("config: ctr.every: %w", err)
	}
	if d <= 0 {
		return errors.New("config: ctr.every must be > 0")
	}
	c.Interval = d
	return nil
}

// CDNConfigured — в конфиге заданы endpoint и bucket, загрузки идут в бакет.
func (c Config) CDNConfigured() bool {
	return strings.TrimSpace(c.Media.CDN.Endpoint) != "" && strings.TrimSpace(c.Media.CDN.Bucket) != ""
}

func fillMedia(m *Media) error {
	c := &m.CDN
	c.Endpoint = strings.TrimSpace(c.Endpoint)
	c.Bucket = strings.TrimSpace(c.Bucket)
	c.AccessKey = strings.TrimSpace(c.AccessKey)
	c.SecretKey = strings.TrimSpace(c.SecretKey)
	c.PublicBase = strings.TrimSpace(c.PublicBase)
	if (c.Endpoint == "") != (c.Bucket == "") {
		return errors.New("config: media.cdn: endpoint и bucket задаются вместе")
	}
	return nil
}

func fillNATS(n *NATS) error {
	n.URL = strings.TrimSpace(n.URL)
	n.Name = strings.TrimSpace(n.Name)
	if n.URL == "" {
		return nil
	}
	if n.Name == "" {
		return errors.New("config: nats.name is required when nats.url is set")
	}
	return nil
}

func oauthRedirect(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("config: iam.oauth_redirect_uri %q", raw)
	}
	return raw, nil
}

func pageOrigins(raw []string) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := map[string]struct{}{}
	for _, item := range raw {
		origin, err := pageOrigin(item)
		if err != nil {
			return nil, err
		}
		if origin == "" {
			continue
		}
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		out = append(out, origin)
	}
	return out, nil
}

func pageOrigin(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if strings.Contains(raw, "*") {
		return "", errors.New("config: cors.origins names each page, not *")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("config: cors origin %q", raw)
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.User != nil || u.Fragment != "" {
		return "", fmt.Errorf("config: cors origin %q", raw)
	}
	return u.Scheme + "://" + u.Host, nil
}
