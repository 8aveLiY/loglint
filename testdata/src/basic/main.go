package main

import "log/slog"

func main() {
	// Lowercase
	slog.Info("starting server on port 8080") // +

	slog.Error("Failed to connect to database") // -

	slog.Warn("Something went wrong") // -

	slog.Debug("retrying connection attempt") // +

	// English only
	slog.Info("запуск сервера") // -

	slog.Warn("server запущен") // -

	slog.Info("server started") // +
}
