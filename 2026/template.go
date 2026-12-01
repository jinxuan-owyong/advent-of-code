package main

import (
	"bufio"
	"log/slog"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
	}
	if err := scanner.Err(); err != nil {
		slog.Error("failed to scan", "error", err)
	}
	result := 0
	slog.Info("result", "data", result)
}
