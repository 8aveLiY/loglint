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

	// Special chars
	slog.Info("server started!") // -

	slog.Warn("something went wrong...") // -

	slog.Error("connection failed:") // -

	slog.Info("server started 🚀") // -

	slog.Warn("warning: \nsomething happened") // -

	slog.Info("server started") // +

	slog.Info("user password: admin123") // -

	apiKey := "secret"
	slog.Debug("api_key=" + apiKey) // -

	token := "abc"
	slog.Info("token: " + token) // -

	slog.Info("user authenticated succesfully") // +

	slog.Info("token validated") // +
}
