.PHONY: build test lint plugin clean

# Собрать standalone бинарь
build:
	go build -o bin/loglint ./cmd/loglint

# Собрать .so плагин для golangci-lint
plugin:
	go build -buildmode=plugin -o bin/loglint.so ./plugin

# Запустить тесты
test:
	go test ./...

# Запустить линтер на самом себе
lint:
	go run ./cmd/loglint/main.go -- ./...

# Почистить бинари
clean:
	rm -rf bin/