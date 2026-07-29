# Config Merge

Safely merge configuration files (JSON/YAML) with conflict detection, multiple merge strategies, and verification.

## Features

- **Multi-format support** — JSON, YAML configuration files
- **Multiple strategies** — deep-merge (default), prefer-base, prefer-override, strict mode
- **Conflict detection** — identifies and reports conflicts during merge
- **Diff tool** — compare two configs and see all differences
- **Validation** — verify config file format and structure
- **Type-safe** — preserves data types during merge
- **Zero dependencies** — built with Go standard library

## Install

```bash
go install github.com/EdgarOrtegaRamirez/config-merge/cmd/config-merge@latest
```

Or download a binary from [releases](https://github.com/EdgarOrtegaRamirez/config-merge/releases).

## Quick Start

```bash
# Merge two configs (deep-merge by default)
config-merge merge base.json override.json

# Merge with strategy
config-merge merge base.json override.json --strategy deep-merge

# Write to output file
config-merge merge base.json override.json -o merged.json

# Output as YAML
config-merge merge base.json override.json --format yaml

# Compare two configs
config-merge diff config1.json config2.json

# Validate config
config-merge validate app-config.yaml
```

## Commands

### `merge`

Merge two configuration files with strategy options.

```bash
config-merge merge <base> <override> [options]
```

**Strategies:**
- `deep-merge` — Recursively merge, prefer override values (default)
- `prefer-base` — Keep all base values, ignore override
- `prefer-override` — Use all override values
- `strict` — Detect conflicts but preserve base values

**Options:**
- `--strategy` — Merge strategy to use
- `--output, -o` — Write output to file (default: stdout)
- `--format, -f` — Output format: json, yaml (default: json)

### `diff`

Show differences between two configuration files.

```bash
config-merge diff <file1> <file2>
```

Displays all keys that differ between the two files with their values.

### `validate`

Validate configuration file format and structure.

```bash
config-merge validate <file>
```

Checks that the file is valid JSON/YAML and reports basic statistics.

## Use Cases

- **Environment configs** — Merge development, staging, and production configs safely
- **Override values** — Apply environment-specific overrides without losing defaults
- **Config migration** — Compare configs across versions and detect breaking changes
- **Multi-source setup** — Combine configs from multiple sources with conflict reporting
- **CI/CD pipelines** — Automate config assembly with verification

## Example

**base.json:**
```json
{
  "app": "myapp",
  "server": {
    "host": "localhost",
    "port": 8080,
    "timeout": 30
  },
  "database": {
    "host": "db.local",
    "port": 5432
  }
}
```

**prod.json:**
```json
{
  "server": {
    "port": 443,
    "timeout": 60
  },
  "database": {
    "host": "prod.db.aws.com"
  }
}
```

**Command:**
```bash
config-merge merge base.json prod.json --output merged.json
```

**Result (merged.json):**
```json
{
  "app": "myapp",
  "server": {
    "host": "localhost",
    "port": 443,
    "timeout": 60
  },
  "database": {
    "host": "prod.db.aws.com",
    "port": 5432
  }
}
```

## Merge Strategies

| Strategy | Behavior |
|----------|----------|
| **deep-merge** | Recursively merge nested objects; override values take precedence |
| **prefer-base** | Keep all base values; ignore anything in override that differs |
| **prefer-override** | Use all override values; only add missing keys from base |
| **strict** | Deep merge but flag any conflicting values |

## Supported Formats

- `.json` — JSON configuration
- `.yaml`, `.yml` — YAML configuration

## Architecture

```
config-merge/
├── cmd/config-merge/main.go    # CLI entry point
├── internal/
│   ├── cli/cli.go              # Command handlers
│   ├── merger/merger.go        # Merge logic and strategies
│   └── output/output.go        # Format handlers
├── tests/                      # Integration tests
├── go.mod
├── README.md
└── LICENSE
```

## License

MIT — see [LICENSE](LICENSE) for details.
