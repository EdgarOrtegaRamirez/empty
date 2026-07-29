package merger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Strategy string

const (
	StrategyDeepMerge    Strategy = "deep-merge"
	StrategyPreferBase   Strategy = "prefer-base"
	StrategyPreferOverride Strategy = "prefer-override"
	StrategyStrict       Strategy = "strict"
)

type Conflict struct {
	Path          string
	BaseValue     interface{}
	OverrideValue interface{}
}

type Difference struct {
	Path   string
	Value1 interface{}
	Value2 interface{}
}

func LoadConfig(file string) (map[string]interface{}, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	ext := filepath.Ext(file)
	var cfg map[string]interface{}

	switch ext {
	case ".json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("invalid JSON: %w", err)
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("invalid YAML: %w", err)
		}
	case ".toml":
		return nil, fmt.Errorf("TOML support requires additional setup")
	default:
		return nil, fmt.Errorf("unsupported format: %s", ext)
	}

	return cfg, nil
}

func Merge(base, override map[string]interface{}, strategy Strategy) (map[string]interface{}, []Conflict) {
	result := make(map[string]interface{})
	var conflicts []Conflict

	switch strategy {
	case StrategyDeepMerge:
		result, conflicts = deepMerge(base, override)
	case StrategyPreferBase:
		result = copyMap(base)
	case StrategyPreferOverride:
		result = copyMap(override)
	case StrategyStrict:
		result, conflicts = strictMerge(base, override)
	default:
		result, conflicts = deepMerge(base, override)
	}

	return result, conflicts
}

func deepMerge(base, override map[string]interface{}) (map[string]interface{}, []Conflict) {
	result := copyMap(base)
	var conflicts []Conflict

	for key, value := range override {
		if baseVal, exists := result[key]; exists {
			if baseMap, ok1 := baseVal.(map[string]interface{}); ok1 {
				if overrideMap, ok2 := value.(map[string]interface{}); ok2 {
					merged, subConflicts := deepMerge(baseMap, overrideMap)
					result[key] = merged
					for _, c := range subConflicts {
						conflicts = append(conflicts, Conflict{
							Path:          key + "." + c.Path,
							BaseValue:     c.BaseValue,
							OverrideValue: c.OverrideValue,
						})
					}
					continue
				}
			}
			if !equals(baseVal, value) {
				conflicts = append(conflicts, Conflict{
					Path:          key,
					BaseValue:     baseVal,
					OverrideValue: value,
				})
			}
		}
		result[key] = value
	}

	return result, conflicts
}

func strictMerge(base, override map[string]interface{}) (map[string]interface{}, []Conflict) {
	result := make(map[string]interface{})
	var conflicts []Conflict

	for key, value := range base {
		if overrideVal, exists := override[key]; exists {
			if baseMap, ok1 := value.(map[string]interface{}); ok1 {
				if overrideMap, ok2 := overrideVal.(map[string]interface{}); ok2 {
					merged, subConflicts := strictMerge(baseMap, overrideMap)
					result[key] = merged
					conflicts = append(conflicts, subConflicts...)
					continue
				}
			}
			if !equals(value, overrideVal) {
				conflicts = append(conflicts, Conflict{
					Path:          key,
					BaseValue:     value,
					OverrideValue: overrideVal,
				})
			}
			result[key] = value
		} else {
			result[key] = value
		}
	}

	return result, conflicts
}

func Diff(cfg1, cfg2 map[string]interface{}) []Difference {
	var diffs []Difference
	diffKeys(cfg1, cfg2, "", &diffs)
	diffKeys(cfg2, cfg1, "", &diffs)
	return diffs
}

func diffKeys(cfg1, cfg2 map[string]interface{}, prefix string, diffs *[]Difference) {
	for key, val1 := range cfg1 {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}

		if val2, exists := cfg2[key]; exists {
			if map1, ok1 := val1.(map[string]interface{}); ok1 {
				if map2, ok2 := val2.(map[string]interface{}); ok2 {
					diffKeys(map1, map2, path, diffs)
					continue
				}
			}

			if !equals(val1, val2) {
				*diffs = append(*diffs, Difference{
					Path:   path,
					Value1: val1,
					Value2: val2,
				})
			}
		} else {
			*diffs = append(*diffs, Difference{
				Path:   path,
				Value1: val1,
				Value2: nil,
			})
		}
	}
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		if subMap, ok := v.(map[string]interface{}); ok {
			result[k] = copyMap(subMap)
		} else {
			result[k] = v
		}
	}
	return result
}

func equals(a, b interface{}) bool {
	aJSON, _ := json.Marshal(a)
	bJSON, _ := json.Marshal(b)
	return string(aJSON) == string(bJSON)
}
