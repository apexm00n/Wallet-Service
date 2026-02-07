package migrations

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/rs/zerolog"
)

func RunMigrations(db *sql.DB, log zerolog.Logger) error {
	log = log.With().Str("component", "migrations").Logger()
	// подключение
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("create postgres driver: %w", err)
	}

	migrationsPath, err := findMigrationsPath()
	if err != nil {
		return err
	}
	sourceURL := "file://" + migrationsPath
	log.Debug().Str("source", sourceURL).Msg("migrations source")

	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("get version before up: %w", err)
	}
	if dirty {
		return fmt.Errorf("migration state is dirty (version %d); fix manually or run Down and Up again", version)
	}
	// запуск
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}

	// проверка версии и dirty
	version, dirty, err = m.Version()
	if err != nil {
		return fmt.Errorf("get version after up: %w", err)
	}
	if dirty {
		return fmt.Errorf("migration state is dirty after up (version %d)", version)
	}

	log.Info().Uint("version", version).Msg("migrations applied, current version")
	return nil
}

func findMigrationsPath() (string, error) {
	for _, path := range []string{"./migrations", "migrations", "/migrations"} {
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		if _, err := os.Stat(abs); err != nil {
			continue
		}
		return abs, nil
	}
	return "", fmt.Errorf("migrations directory not found (tried ./migrations, migrations, /migrations)")
}
