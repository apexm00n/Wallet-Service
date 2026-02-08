package app

import (
	"context"
	"database/sql"
	"fmt"
	"wallet-service/internal/handler"
	"wallet-service/internal/infra/config"
	"wallet-service/internal/infra/migrations"
	"wallet-service/internal/repository"
	"wallet-service/internal/server"
	"wallet-service/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/zerolog"
)

type Container struct {
	Server *server.Server
	Pool   *pgxpool.Pool
	Config config.Config
}

func NewContainer(cfg config.Config, log zerolog.Logger) (*Container, error) {
	ctx := context.Background()
	log = log.With().Str("component", "container").Logger()
	log.Info().Msg("Connecting to database...")

	// подключение к бд
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse DSN: %w", err)
	}
	poolConfig.MaxConns = int32(cfg.DBMaxOpenConns)
	poolConfig.MinConns = int32(cfg.DBMaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.DBConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.DBConnMaxLifetime / 2

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to database")
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	log.Info().Msg("Database connected")

	// запуск миграций
	if err := runMigrations(cfg, log); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}
	log.Info().Msg("Migrations completed")
	
	// инициализация слоев 
	repo := repository.New(pool, cfg.DBQueryTimeout)
	svc := service.New(repo, log)
	h := handler.New(svc)
	srv := server.New(h, log)

	return &Container{
		Server: srv,
		Pool:   pool,
		Config: cfg,
	}, nil
}

func (c *Container) Close() error {
	if c.Server != nil {
		if err := c.Server.Shutdown(); err != nil {
			return err
		}
	}
	if c.Pool != nil {
		c.Pool.Close()
	}
	return nil
}

func runMigrations(cfg config.Config, log zerolog.Logger) error {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return fmt.Errorf("open db for migrations: %w", err)
	}
	defer db.Close()
	return migrations.RunMigrations(db, log)
}
