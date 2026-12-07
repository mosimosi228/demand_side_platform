package config

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	defaultFlush      = time.Minute
	defaultRefill     = time.Second
	defaultLeaseTTL   = 2 * time.Minute
	defaultHorizon    = 5 * time.Second
	defaultOutboxSync = 50 * time.Millisecond
	defaultOutboxDir  = "data/finance-outbox"
	defaultNode       = "local"
)

// File — сырой YAML модуля.
type File struct {
	Flush      string `yaml:"flush"`
	Refill     string `yaml:"refill"`
	LeaseTTL   string `yaml:"lease_ttl"`
	Horizon    string `yaml:"horizon"`
	OutboxDir  string `yaml:"outbox_dir"`
	OutboxSync string `yaml:"outbox_sync"`
}

// Config — длительности кошелька и имя ноды.
type Config struct {
	Flush      time.Duration
	Refill     time.Duration
	LeaseTTL   time.Duration
	Horizon    time.Duration
	OutboxDir  string
	OutboxSync time.Duration
	Node       string
}

// Load читает YAML. Пустая длительность становится дефолтом.
// Отрицательная или нулевая длительность останавливает старт.
// Пустое имя ноды — local, когда NATS не задан.
func Load(path, node string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("finance config: read: %w", err)
	}
	var file File
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return Config{}, fmt.Errorf("finance config: decode: %w", err)
	}
	flush, err := durationOr(file.Flush, defaultFlush, "flush")
	if err != nil {
		return Config{}, err
	}
	refill, err := durationOr(file.Refill, defaultRefill, "refill")
	if err != nil {
		return Config{}, err
	}
	ttl, err := durationOr(file.LeaseTTL, defaultLeaseTTL, "lease_ttl")
	if err != nil {
		return Config{}, err
	}
	horizon, err := durationOr(file.Horizon, defaultHorizon, "horizon")
	if err != nil {
		return Config{}, err
	}
	syncEvery, err := durationOr(file.OutboxSync, defaultOutboxSync, "outbox_sync")
	if err != nil {
		return Config{}, err
	}
	dir := strings.TrimSpace(file.OutboxDir)
	if dir == "" {
		dir = defaultOutboxDir
	}
	node = strings.TrimSpace(node)
	if node == "" {
		node = defaultNode
	}
	return Config{
		Flush:      flush,
		Refill:     refill,
		LeaseTTL:   ttl,
		Horizon:    horizon,
		OutboxDir:  dir,
		OutboxSync: syncEvery,
		Node:       node,
	}, nil
}

func durationOr(raw string, fallback time.Duration, field string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("finance config: %s: %w", field, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("finance config: %s must be > 0", field)
	}
	return d, nil
}

// Defaults собирает конфиг без файла. Нужен тестам.
func Defaults(node string) Config {
	node = strings.TrimSpace(node)
	if node == "" {
		node = defaultNode
	}
	return Config{
		Flush:      defaultFlush,
		Refill:     defaultRefill,
		LeaseTTL:   defaultLeaseTTL,
		Horizon:    defaultHorizon,
		OutboxDir:  defaultOutboxDir,
		OutboxSync: defaultOutboxSync,
		Node:       node,
	}
}
