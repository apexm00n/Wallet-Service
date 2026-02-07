package main

import (
	"wallet-service/internal/app"
	"wallet-service/internal/infra/config"
	"wallet-service/internal/infra/logger"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)
	log.Info().Msg("Starting Wallet Service...")

	log.Info().Msg("Initializing container...")
	container, err := app.NewContainer(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Container init error")
	}
	defer container.Close()
}
