package config

import (
	"errors"
	"flag"
	"strings"
	"time"
)

const (
	ModeMic      = "mic"
	ModeAccel    = "accel"
	ModeKeyboard = "keyboard"
)

// Config holds runtime options.
type Config struct {
	Mode        string
	Sensitivity float64
	Cooldown    time.Duration
	Device      int
	AssetPath   string
}

func Parse() (Config, error) {
	cfg := Config{}
	flag.StringVar(&cfg.Mode, "mode", ModeMic, "input mode: mic|accel|keyboard")
	flag.Float64Var(&cfg.Sensitivity, "sensitivity", 2.5, "detection sensitivity multiplier")
	cooldownMS := flag.Int("cooldown", 300, "minimum milliseconds between triggers")
	flag.IntVar(&cfg.Device, "device", -1, "optional microphone device index")
	flag.StringVar(&cfg.AssetPath, "asset", "assets/impact.wav", "path to WAV sound asset")
	flag.Parse()

	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	cfg.Cooldown = time.Duration(*cooldownMS) * time.Millisecond
	if cfg.Sensitivity <= 0 {
		return Config{}, errors.New("sensitivity must be > 0")
	}
	if cfg.Cooldown < 50*time.Millisecond {
		return Config{}, errors.New("cooldown must be >= 50ms")
	}
	switch cfg.Mode {
	case ModeMic, ModeAccel, ModeKeyboard:
		return cfg, nil
	default:
		return Config{}, errors.New("invalid mode, expected mic|accel|keyboard")
	}
}
