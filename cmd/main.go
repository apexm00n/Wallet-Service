package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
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
	defer func() {
		if err := container.Close(); err != nil {
			log.Error().Err(err).Msg("Error closing container")
		}
	}()

	go func() {
		if err := container.Server.Start(cfg.HTTPAddr); err != nil {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	log.Info().Str("addr", cfg.HTTPAddr).Msg("Server started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := container.Server.Shutdown(); err != nil {
		log.Error().Err(err).Msg("Server shutdown error")
	}

	<-ctx.Done()
	log.Info().Msg("Server stopped")
}
