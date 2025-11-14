package slogr

import (
	"log/slog"
	"strings"
)

// LevelFatal is a level above Error for fatal errors
const LevelFatal slog.Level = slog.LevelError + 4

func ParseLevel(s string) slog.Level {
	switch strings.ToUpper(s) {
	case "INFO":
		return slog.LevelInfo
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	case "DEBUG":
		return slog.LevelDebug
	case "FATAL":
		return LevelFatal
	default:
		return slog.LevelInfo
	}
}
