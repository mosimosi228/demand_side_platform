package config

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen   string   `yaml:"listen"`
	Log      Log      `yaml:"log"`
	Postgres Postgres `yaml:"postgres"`
	CORS     CORS     `yaml:"cors"`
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
