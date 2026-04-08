# loglint

A Go linter for validating log messages style and security.

## Rules

| Rule | Description | Example (bad) | Example (good) |
|------|-------------|---------------|----------------|
| `lowercase` | Message must start with lowercase letter | `"Starting server"` | `"starting server"` |
| `english` | Message must be in English only | `"запуск сервера"` | `"starting server"` |
| `specchars` | No special chars or emoji | `"started!"` | `"started"` |
| `sensitive` | No sensitive data | `"token: " + t` | `"token validated"` |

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

## Development

```bash
# Run tests
make test

# Build standalone binary
make build

# Run linter on this project
make lint
```

## Project structure

```
loglint/
├── cmd/loglint/      # standalone entry point
├── internal/
│   ├── analyzer/     # core analysis.Analyzer
│   ├── logcall/      # AST-based log call detector
│   └── rules/        # individual rules
├── plugin/           # golangci-lint plugin entry point
└── testdata/         # test fixtures
```