# AGENTS.md — Config Merge

## Project Overview

Config Merge is a Go CLI tool for safely merging JSON/YAML configuration files with conflict detection and multiple merge strategies.

## Build & Test

```bash
go build ./cmd/config-merge/
go test ./...
go vet ./...
```

## Running

```bash
# Merge two configs
./config-merge merge base.json override.json

# Merge with strategy
./config-merge merge base.json override.json --strategy deep-merge

# Compare configs
./config-merge diff config1.json config2.json

# Validate config
./config-merge validate app.yaml

# Output in different format
./config-merge merge base.json override.json --format yaml -o merged.yaml
```

## Project Structure

```
config-merge/
├── cmd/config-merge/main.go     # CLI entry point
├── internal/cli/cli.go          # Command handlers (merge, diff, validate)
├── internal/merger/merger.go    # Core merge logic and strategies
├── internal/output/output.go    # Format handlers (JSON, YAML)
└── tests/                       # Integration tests
```

## Key Modules

### cli/cli.go
- `Run()` — Main CLI entry point
- `cmdMerge()` — Merge two config files
- `cmdDiff()` — Show differences between configs
- `cmdValidate()` — Validate config file

### merger/merger.go
- `LoadConfig()` — Load JSON/YAML config file
- `Merge()` — Merge two configs with strategy
- `deepMerge()` — Deep merge implementation (recursive)
- `strictMerge()` — Strict merge (conflict detection)
- `Diff()` — Find differences between two configs
- `Strategy` — Type for merge strategies

### output/output.go
- `Format()` — Format config to JSON/YAML string
- `formatJSON()` — JSON formatter
- `formatYAML()` — YAML formatter

## Merge Strategies

| Strategy | Behavior |
|----------|----------|
| `deep-merge` | Recursively merge; override values win |
| `prefer-base` | Keep base values; ignore conflicting overrides |
| `prefer-override` | Use all override values |
| `strict` | Detect conflicts but preserve base values |

## Conflict Detection

Conflicts are detected when:
- Same key exists in both base and override
- Values are different (non-recursive comparison at leaf level)
- For nested objects, conflicts are reported with dotted paths (e.g., "server.port")

## Adding Support for New Formats

1. Add format detection in `LoadConfig()` (switch on file extension)
2. Add unmarshaling logic for the new format
3. Add formatter in `output.go` with format string handler
4. Update README with new format

## Testing

Run tests with:
```bash
go test -v ./...
```

Tests cover:
- Deep merge with nested objects
- Conflict detection
- All merge strategies
- Config diff functionality
