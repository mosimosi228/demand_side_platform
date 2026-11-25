package budget

import (
	"fmt"
	"strings"
	"time"
)

const (
	defaultShards = 16
	maxShards     = 64
	maxGrantCamps = 500
)

// Settings — конфиг лимита одного процесса.
type Settings struct {
	Shards      int
	LossTTL     time.Duration
	WinTTL      time.Duration
	Tick        time.Duration
	DayLocation *time.Location
	Advertise   string
}

// Defaults — стартовые значения, если в YAML секции нет.
func Defaults() Settings {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		loc = time.FixedZone("MSK", 3*3600)
	}
	return Settings{
		Shards:      defaultShards,
		LossTTL:     5 * time.Second,
		WinTTL:      30 * time.Minute,
		Tick:        time.Second,
		DayLocation: loc,
	}
}

// ParseSettings читает поля YAML. Пустые строки оставляют дефолты.
func ParseSettings(shards int, lossTTL, winTTL, tick, timezone, advertise string) (Settings, error) {
	s := Defaults()
	if shards != 0 {
		s.Shards = shards
	}
	if lossTTL != "" {
		d, err := time.ParseDuration(lossTTL)
		if err != nil {
			return Settings{}, fmt.Errorf("budget.loss_ttl: %w", err)
		}
		s.LossTTL = d
	}
	if winTTL != "" {
		d, err := time.ParseDuration(winTTL)
		if err != nil {
			return Settings{}, fmt.Errorf("budget.win_ttl: %w", err)
		}
		s.WinTTL = d
	}
	if tick != "" {
		d, err := time.ParseDuration(tick)
		if err != nil {
			return Settings{}, fmt.Errorf("budget.tick: %w", err)
		}
		s.Tick = d
	}
	if timezone != "" {
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			return Settings{}, fmt.Errorf("budget.day_timezone: %w", err)
		}
		s.DayLocation = loc
	}
	s.Advertise = strings.TrimRight(advertise, "/")
	return s.withDefaults(), nil
}

func (s Settings) withDefaults() Settings {
	d := Defaults()
	if s.Shards <= 0 {
		s.Shards = d.Shards
	}
	if s.Shards > maxShards {
		s.Shards = maxShards
	}
	if s.LossTTL <= 0 {
		s.LossTTL = d.LossTTL
	}
	if s.WinTTL <= 0 {
		s.WinTTL = d.WinTTL
	}
	if s.Tick <= 0 {
		s.Tick = d.Tick
	}
	if s.DayLocation == nil {
		s.DayLocation = d.DayLocation
	}
	return s
}
