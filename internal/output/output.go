package output

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

func Format(cfg map[string]interface{}, format string) (string, error) {
	switch format {
	case "json":
		return formatJSON(cfg)
	case "yaml":
		return formatYAML(cfg)
	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}
}

func formatJSON(cfg map[string]interface{}) (string, error) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func formatYAML(cfg map[string]interface{}) (string, error) {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
