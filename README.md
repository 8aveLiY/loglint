# loglint

A Go linter for validating log messages style and security.  
Compatible with `golangci-lint` and `go vet`.

## Rules

| Rule         | Description                          | Example (bad)        | Example (good)      |
|--------------|--------------------------------------|----------------------|---------------------|
| `lowercase`  | Message must start with lowercase    | `"Starting server"`  | `"starting server"` |
| `english`    | Message must be in English only      | `"запуск сервера"`   | `"starting server"` |
| `specchars`  | No special chars or emoji            | `"started! 🚀"`      | `"started"`         |
| `sensitive`  | No sensitive data leaks              | `"token: " + t`      | `"token validated"` |

## Supported loggers

- `log/slog`
- `go.uber.org/zap`

## Installation

### As standalone tool (go vet)

```bash
go install github.com/8aveLiY/loglint/cmd/loglint@latest
go vet -vettool=$(which loglint) ./...
```

### As golangci-lint plugin

1. Build the plugin:

```bash
make plugin
```

2. Add to `.golangci.yml`:

```yaml
linters-settings:
  custom:
    loglint:
      path: bin/loglint.so
      description: Linter for log message style and security
      original-url: github.com/8aveLiY/loglint
```

3. Run:

```bash
golangci-lint run --enable loglint
```

## Configuration

Create `.loglint.yml` in your project root:

```yaml
rules:
  lowercase:
    enabled: true
  english:
    enabled: true
  specchars:
    enabled: true
  sensitive:
    enabled: true
    extra_keywords:
      - "internal_id"
      - "phone"
      - "user_id"
```

If `.loglint.yml` is not found, all rules are enabled by default.

## Development

```bash
# Run tests
make test

# Build standalone binary
make build

# Build golangci-lint plugin (.so)
make plugin

# Run linter on this project
make lint
```

## Project structure

```
loglint/
├── cmd/loglint/          # standalone entry point (go vet)
├── internal/
│   ├── analyzer/         # core analysis.Analyzer
│   ├── config/           # yaml config loader
│   ├── logcall/          # AST-based log call detector
│   └── rules/            # individual rules + unit tests
├── plugin/               # golangci-lint plugin entry point
├── testdata/src/basic/   # test fixtures
├── .github/workflows/    # CI/CD
├── .golangci.yml         # golangci-lint config
├── .loglint.yml          # loglint config
└── Makefile
```

## CI

Every push and pull request runs:

- `go build ./...`
- `go test -v -race ./...`
- `go run ./cmd/loglint/main.go -- ./...`