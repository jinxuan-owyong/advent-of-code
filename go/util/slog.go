package util

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
)

func CheckLogLevel() {
	levelStr := flag.String("level", "info", "log level: debug, info, warn, error")
	flag.Parse()

	level, err := parseLevel(*levelStr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	})))
}

func parseLevel(s string) (slog.Level, error) {
	switch s {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unknown level %q (use debug, info, warn, error)", s)
	}
}
