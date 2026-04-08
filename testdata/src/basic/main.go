package main

import "log/slog"

func main() {
	slog.Info("starting server on port 8080") // +

	slog.Error("Failed to connect to database") // -

	slog.Warn("Something went wrong") // -

	slog.Debug("retrying connection attempt") // +
}
