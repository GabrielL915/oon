package main

import (
	"log"
	"os"

	"github.com/gabriell915/oon/internal/audio"
	"github.com/gabriell915/oon/internal/config"
	"github.com/gabriell915/oon/internal/logger"
	"github.com/gabriell915/oon/internal/transcribe"
	"github.com/gabriell915/oon/internal/ui"
)

func main() {
	appDir, err := config.AppDataDir()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(appDir, 0755); err != nil {
		log.Fatal(err)
	}
	if err := logger.Init(appDir); err != nil {
		log.Fatal(err)
	}
	defer logger.Close()

	logger.Info("oon starting")

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed: %v", err)
	}

	t, err := transcribe.New(appDir, func(status string) {
		logger.Info(status)
	})
	if err != nil {
		logger.Error("transcriber init failed: %v", err)
		log.Fatal(err)
	}

	rec, err := audio.NewRecorder()
	if err != nil {
		logger.Error("audio init failed: %v", err)
		log.Fatal(err)
	}

	mics, err := rec.ListMics()
	if err != nil {
		logger.Error("mic enumeration failed: %v", err)
	}
	logger.Info("detected %d microphones", len(mics))

	app := ui.NewApp(cfg, rec, t, mics)
	if err := app.TestMicPermission(); err != nil {
		logger.Error("mic check: %v", err)
		app.SetInitialStatus(err.Error() + " — open ms-settings:privacy-microphone")
	}
	app.Run()
}
