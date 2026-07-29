package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/EdgarOrtegaRamirez/config-merge/internal/merger"
	"github.com/EdgarOrtegaRamirez/config-merge/internal/output"
)

func Run(args []string) error {
	if len(args) < 1 {
		return printUsage()
	}

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "merge":
		return cmdMerge(rest)
	case "diff":
		return cmdDiff(rest)
	case "validate":
		return cmdValidate(rest)
	case "help", "--help", "-h":
		return printUsage()
	default:
		return fmt.Errorf("unknown command: %s", cmd)
	}
}

func cmdMerge(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: config-merge merge <base> <override> [options]")
	}

	baseFile := args[0]
	overrideFile := args[1]
	strategy := merger.StrategyDeepMerge
	outputFile := ""
	outputFormat := "json"

	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "--strategy":
			i++
			if i < len(args) {
				strategy = merger.Strategy(args[i])
			}
		case "--output", "-o":
			i++
			if i < len(args) {
				outputFile = args[i]
			}
		case "--format", "-f":
			i++
			if i < len(args) {
				outputFormat = args[i]
			}
		}
	}

	base, err := merger.LoadConfig(baseFile)
	if err != nil {
		return fmt.Errorf("failed to load base config: %w", err)
	}

	override, err := merger.LoadConfig(overrideFile)
	if err != nil {
		return fmt.Errorf("failed to load override config: %w", err)
	}

	result, conflicts := merger.Merge(base, override, strategy)

	if len(conflicts) > 0 {
		fmt.Fprintf(os.Stderr, "Warning: %d conflict(s) detected during merge:\n", len(conflicts))
		for _, c := range conflicts {
			fmt.Fprintf(os.Stderr, "  - %s: %v vs %v\n", c.Path, c.BaseValue, c.OverrideValue)
		}
	}

	out, err := output.Format(result, outputFormat)
	if err != nil {
		return fmt.Errorf("failed to format output: %w", err)
	}

	if outputFile != "" {
		if err := os.WriteFile(outputFile, []byte(out), 0o644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Merged config written to %s\n", outputFile)
	} else {
		fmt.Println(out)
	}

	return nil
}

func cmdDiff(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: config-merge diff <file1> <file2>")
	}

	file1 := args[0]
	file2 := args[1]

	cfg1, err := merger.LoadConfig(file1)
	if err != nil {
		return fmt.Errorf("failed to load %s: %w", file1, err)
	}

	cfg2, err := merger.LoadConfig(file2)
	if err != nil {
		return fmt.Errorf("failed to load %s: %w", file2, err)
	}

	diff := merger.Diff(cfg1, cfg2)

	if len(diff) == 0 {
		fmt.Println("No differences found")
		return nil
	}

	fmt.Printf("Found %d difference(s):\n", len(diff))
	for _, d := range diff {
		fmt.Printf("  %s:\n", d.Path)
		fmt.Printf("    File 1: %v\n", d.Value1)
		fmt.Printf("    File 2: %v\n", d.Value2)
	}

	return nil
}

func cmdValidate(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: config-merge validate <file>")
	}

	file := args[0]

	cfg, err := merger.LoadConfig(file)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if cfg == nil {
		return fmt.Errorf("validation failed: empty config")
	}

	fmt.Printf("✓ Config '%s' is valid\n", filepath.Base(file))
	fmt.Printf("  Format: %s\n", inferFormat(file))
	fmt.Printf("  Keys: %d\n", countKeys(cfg))

	return nil
}

func printUsage() error {
	fmt.Println("config-merge — Safely merge configuration files")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  config-merge merge <base> <override> [options]  Merge two config files")
	fmt.Println("  config-merge diff <file1> <file2>              Show differences between configs")
	fmt.Println("  config-merge validate <file>                   Validate config file format")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  merge      Merge base config with override config")
	fmt.Println("  diff       Show differences between two configs")
	fmt.Println("  validate   Validate a config file")
	fmt.Println()
	fmt.Println("Merge Options:")
	fmt.Println("  --strategy        Merge strategy: deep-merge, prefer-base, prefer-override, strict")
	fmt.Println("                    (default: deep-merge)")
	fmt.Println("  --output, -o      Write output to file (default: stdout)")
	fmt.Println("  --format, -f      Output format: json, yaml, toml (default: json)")
	fmt.Println()
	fmt.Println("Supported formats:")
	fmt.Println("  .json, .yaml, .yml, .toml")
	return nil
}

func inferFormat(file string) string {
	switch filepath.Ext(file) {
	case ".json":
		return "JSON"
	case ".yaml", ".yml":
		return "YAML"
	case ".toml":
		return "TOML"
	default:
		return "unknown"
	}
}

func countKeys(cfg interface{}) int {
	if m, ok := cfg.(map[string]interface{}); ok {
		return len(m)
	}
	return 0
}
