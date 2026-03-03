package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yourname/spank-windows/internal/audio"
	"github.com/yourname/spank-windows/internal/config"
	"github.com/yourname/spank-windows/internal/engine"
	"github.com/yourname/spank-windows/internal/input"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	events := make(chan input.Event, 64)

	player, pErr := audio.NewPlayer(cfg.AssetPath, 0.8)
	if pErr != nil {
		log.Printf("warning: %v", pErr)
	}

	src, err := buildInput(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := src.Start(events); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if stopErr := src.Stop(); stopErr != nil {
			log.Printf("input stop warning: %v", stopErr)
		}
	}()

	detector := engine.NewDetector(events, cfg.Cooldown, player)
	go detector.Run(ctx)

	<-ctx.Done()
	close(events)
}

func buildInput(cfg config.Config) (input.InputSource, error) {
	switch cfg.Mode {
	case config.ModeMic:
		return input.NewMicrophoneInput(cfg.Sensitivity, cfg.Device), nil
	case config.ModeAccel:
		return input.NewAccelerometerInput(), nil
	case config.ModeKeyboard:
		return input.NewKeyboardInput(), nil
	default:
		return nil, errors.New("unsupported mode")
	}
}
