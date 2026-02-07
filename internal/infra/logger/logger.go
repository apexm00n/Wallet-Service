package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)


func New(level string) zerolog.Logger {
	output := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor:    false,
	}

	lvl := zerolog.InfoLevel
    if level != "" {
        if p, err := zerolog.ParseLevel(level); err == nil {
            lvl = p
        }
    }

	return zerolog.New(output).
		With().
		Timestamp().
		Logger().
		Level(lvl)
}