package merger

import (
	"testing"
)

func TestDeepMerge(t *testing.T) {
	base := map[string]interface{}{
		"name": "app",
		"db": map[string]interface{}{
			"host": "localhost",
			"port": 5432,
		},
	}

	override := map[string]interface{}{
		"db": map[string]interface{}{
			"port": 3306,
		},
		"cache": "redis",
	}

	result, conflicts := Merge(base, override, StrategyDeepMerge)

	if name, ok := result["name"].(string); !ok || name != "app" {
		t.Errorf("Expected name='app', got %v", result["name"])
	}

	if cache, ok := result["cache"].(string); !ok || cache != "redis" {
		t.Errorf("Expected cache='redis', got %v", result["cache"])
	}

	if db, ok := result["db"].(map[string]interface{}); ok {
		if host, ok := db["host"].(string); !ok || host != "localhost" {
			t.Errorf("Expected db.host='localhost', got %v", db["host"])
		}
		if port, ok := db["port"].(int); !ok || port != 3306 {
			t.Errorf("Expected db.port=3306, got %v", db["port"])
		}
	} else {
		t.Errorf("Expected db to be a map")
	}

	if len(conflicts) != 1 {
		t.Errorf("Expected 1 conflict, got %d", len(conflicts))
	}
}

func TestPreferBase(t *testing.T) {
	base := map[string]interface{}{
		"key": "base-value",
	}

	override := map[string]interface{}{
		"key": "override-value",
	}

	result, _ := Merge(base, override, StrategyPreferBase)

	if val, ok := result["key"].(string); !ok || val != "base-value" {
		t.Errorf("Expected key='base-value', got %v", result["key"])
	}
}

func TestPreferOverride(t *testing.T) {
	base := map[string]interface{}{
		"key": "base-value",
	}

	override := map[string]interface{}{
		"key": "override-value",
	}

	result, _ := Merge(base, override, StrategyPreferOverride)

	if val, ok := result["key"].(string); !ok || val != "override-value" {
		t.Errorf("Expected key='override-value', got %v", result["key"])
	}
}

func TestDiff(t *testing.T) {
	cfg1 := map[string]interface{}{
		"name": "app1",
		"port": 8080,
	}

	cfg2 := map[string]interface{}{
		"name": "app2",
		"port": 8080,
	}

	diffs := Diff(cfg1, cfg2)

	if len(diffs) < 1 {
		t.Errorf("Expected at least 1 difference, got %d", len(diffs))
	}

	found := false
	for _, d := range diffs {
		if d.Path == "name" {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Expected difference at 'name'")
	}
}

func TestStrictMerge(t *testing.T) {
	base := map[string]interface{}{
		"key": "value",
	}

	override := map[string]interface{}{
		"key": "different",
	}

	result, conflicts := Merge(base, override, StrategyStrict)

	if len(conflicts) != 1 {
		t.Errorf("Expected 1 conflict in strict mode, got %d", len(conflicts))
	}

	if val, ok := result["key"].(string); !ok || val != "value" {
		t.Errorf("Expected key='value' (base value), got %v", result["key"])
	}
}
