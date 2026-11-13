package config

import (
	"log/slog"
	"os"

	"github.com/mosimosi228/kit/logger"
)

// Logger starts console and file logging from cfg.
func Logger(cfg Config) *slog.Logger {
	_ = os.MkdirAll(cfg.Log.Dir, 0o755)
	log := logger.StartLogs(&logger.Options{
		Level:          cfg.Log.Level,
		OutputDir:      cfg.Log.Dir,
		OutputFileName: cfg.Log.File,
	}, []logger.LoggerHandler{logger.ConsoleType, logger.FileType})
	slog.SetDefault(log)
	return log
}
