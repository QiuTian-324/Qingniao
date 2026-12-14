package logger

import (
	"log/slog"
	"os"
	"strings"
)

// Init 初始化全局日志器，返回实例便于注入。
func Init(level, format string) *slog.Logger {
	var lv slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	default:
		lv = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lv}
	var h slog.Handler
	if strings.EqualFold(format, "json") {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}

	l := slog.New(h)
	slog.SetDefault(l)
	return l
}

// WithTrace 返回带 traceID 的派生 logger。
func WithTrace(l *slog.Logger, traceID string) *slog.Logger {
	if traceID == "" {
		return l
	}
	return l.With("traceId", traceID)
}
