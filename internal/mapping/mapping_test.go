package mapping

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Create a temporary valid mapping file for testing
	tmpFile := "test_mapping.json"
	content := `{
		"schema": "Infra",
		"object_type": {
			"id": "93",
			"name": "test-type"
		},
		"attributes": {
			"Name": {
				"paths": ["name"],
				"jsm_attribute_id": "391",
				"jsm_attribute_type": {
					"id": 0,
					"name": "Text"
				}
			}
		}
	}`
	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(tmpFile)

	// Test loading valid mapping file
	cfg, err := Load(tmpFile)
	if err != nil {
		t.Fatalf("Failed to load mapping: %v", err)
	}

	if cfg.Schema != "Infra" {
		t.Errorf("Expected schema 'Infra', got '%s'", cfg.Schema)
	}

	if cfg.ObjectType.ID != "93" {
		t.Errorf("Expected object type ID '93', got '%s'", cfg.ObjectType.ID)
	}

	if len(cfg.Attributes) == 0 {
		t.Error("Expected non-empty attributes")
	}
}

func TestLoadNonExistentFile(t *testing.T) {
	_, err := Load("non-existent-file.json")
	if err == nil {
		t.Error("Expected error when loading non-existent file")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	// Create temporary file with invalid JSON
	tmpFile := "test_invalid.json"
	content := `{"invalid": json}`
	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove(tmpFile)

	_, err = Load(tmpFile)
	if err == nil {
		t.Error("Expected error when loading invalid JSON")
	}
}

func TestGetByPath(t *testing.T) {
	data := map[string]any{
		"name": "test-server",
		"server_type": map[string]any{
			"name":  "cx11",
			"cores": 2,
		},
		"public_net": map[string]any{
			"ipv4": map[string]any{
				"ip": "192.168.1.1",
			},
		},
	}

	tests := []struct {
		path     string
		expected any
		found    bool
	}{
		{"name", "test-server", true},
		{"server_type.name", "cx11", true},
		{"server_type.cores", 2, true},
		{"public_net.ipv4.ip", "192.168.1.1", true},
		{"non.existent.path", nil, false},
		{"server_type.non.existent", nil, false},
	}

	for _, tt := range tests {
		result, found := getByPath(data, tt.path)
		if found != tt.found {
			t.Errorf("getByPath(%s): expected found=%v, got %v", tt.path, tt.found, found)
		}
		if found && result != tt.expected {
			t.Errorf("getByPath(%s): expected %v, got %v", tt.path, tt.expected, result)
		}
	}
}

func TestFirstNonEmpty(t *testing.T) {
	data := map[string]any{
		"name": "",
		"server_type": map[string]any{
			"name": "cx11",
		},
	}

	// Test with multiple paths, first empty, second valid
	result, found := firstNonEmpty(data, []string{"name", "server_type.name"})
	if !found {
		t.Error("Expected to find value in second path")
	}
	if result != "cx11" {
		t.Errorf("Expected 'cx11', got %v", result)
	}

	// Test with all empty paths
	result, found = firstNonEmpty(data, []string{"non.existent", "also.non.existent"})
	if found {
		t.Error("Expected not to find value")
	}
}

func TestRenderTemplate(t *testing.T) {
	data := map[string]any{
		"name": "test-server",
		"datacenter": map[string]any{
			"location": map[string]any{
				"name": "nbg1",
			},
		},
		"server_type": map[string]any{
			"name": "cx11",
		},
	}

	template := "Server {{name}} @ {{datacenter.location.name}} (type: {{server_type.name}})"
	expected := "Server test-server @ nbg1 (type: cx11)"

	result := renderTemplate(template, data)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestBuildAttributes(t *testing.T) {
	cfg := &Config{
		Attributes: map[string]AttrRule{
			"Name": {
				Paths: []string{"name"},
			},
			"ServerType": {
				Paths: []string{"server_type.name"},
			},
			"Description": {
				Template: "Server {{name}}",
				Default:  "N/A",
			},
		},
	}

	server := map[string]any{
		"name": "test-server",
		"server_type": map[string]any{
			"name": "cx11",
		},
	}

	attrs, err := BuildAttributes(cfg, server)
	if err != nil {
		t.Fatalf("Failed to build attributes: %v", err)
	}

	if attrs["Name"] != "test-server" {
		t.Errorf("Expected Name='test-server', got %v", attrs["Name"])
	}

	if attrs["ServerType"] != "cx11" {
		t.Errorf("Expected ServerType='cx11', got %v", attrs["ServerType"])
	}

	if attrs["Description"] != "Server test-server" {
		t.Errorf("Expected Description='Server test-server', got %v", attrs["Description"])
	}
}

func TestBuildAttributesRequiredField(t *testing.T) {
	cfg := &Config{
		Attributes: map[string]AttrRule{
			"RequiredField": {
				Paths:    []string{"required_field"},
				Required: true,
			},
		},
	}

	server := map[string]any{
		"name": "test-server", // required_field is missing
	}

	_, err := BuildAttributes(cfg, server)
	if err == nil {
		t.Error("Expected error for missing required field")
	}
}

func TestBuildJSMPayload(t *testing.T) {
	cfg := &Config{
		ObjectType: ObjectType{
			ID:   "93",
			Name: "test-type",
		},
		Attributes: map[string]AttrRule{
			"Name": {
				Paths:            []string{"name"},
				JSMAttributeID:   "391",
				JSMAttributeType: &JSMAttributeType{ID: 0, Name: "Text"},
			},
			"ServerType": {
				Paths:            []string{"server_type.name"},
				JSMAttributeID:   "392",
				JSMAttributeType: &JSMAttributeType{ID: 0, Name: "Text"},
			},
		},
	}

	server := map[string]any{
		"name": "test-server",
		"server_type": map[string]any{
			"name": "cx11",
		},
	}

	payload, err := BuildJSMPayload(cfg, server)
	if err != nil {
		t.Fatalf("Failed to build JSM payload: %v", err)
	}

	if payload["objectTypeId"] != "93" {
		t.Errorf("Expected objectTypeId='93', got %v", payload["objectTypeId"])
	}

	attributes, ok := payload["attributes"].([]map[string]any)
	if !ok {
		t.Fatal("Expected attributes to be []map[string]any")
	}

	if len(attributes) != 2 {
		t.Errorf("Expected 2 attributes, got %d", len(attributes))
	}
}
