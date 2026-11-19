package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/mosimosi228/kit/iam"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen   string   `yaml:"listen"`
	Log      Log      `yaml:"log"`
	Postgres Postgres `yaml:"postgres"`
	CORS     CORS     `yaml:"cors"`
	IAM      IAM      `yaml:"iam"`
}

// IAM is the kit/iam client. Every field is required; without them the process does not start.
type IAM struct {
	URL          string `yaml:"url"`
	ProjectID    string `yaml:"project_id"`
	OrgID        string `yaml:"org_id"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
}

type Log struct {
	Level string `yaml:"level"`
	Dir   string `yaml:"dir"`
	File  string `yaml:"file"`
}

type Postgres struct {
	DSN string `yaml:"dsn"`
}

// CORS lists browser page addresses allowed to call the API.
type CORS struct {
	Origins []string `yaml:"origins"`
}

// Load reads YAML config from path.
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
	origins, err := pageOrigins(cfg.CORS.Origins)
	if err != nil {
		return Config{}, err
	}
	cfg.CORS.Origins = origins
	return cfg, nil
}

// IamConfig builds the kit IAM client config. GetUser sends the client credentials, so every field is required.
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
