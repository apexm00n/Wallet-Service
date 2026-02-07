package main

import (
	"wallet-service/internal/infra/config"
	"wallet-service/internal/infra/logger"
)


func main () {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)
	log.Info().Msg("Starting Wallet Service...")
}