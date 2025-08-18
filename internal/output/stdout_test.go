package output

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestPrintJSON(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	defer func() {
		os.Stdout = oldStdout
	}()

	// Test data
	payload := []map[string]any{
		{
			"id":   "1",
			"name": "server1",
		},
		{
			"id":   "2",
			"name": "server2",
		},
	}

	// Call the function
	err := PrintJSON(payload)
	if err != nil {
		t.Fatalf("PrintJSON failed: %v", err)
	}

	// Close the pipe and read the output
	w.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Verify the output is valid JSON
	var result []map[string]any
	err = json.Unmarshal([]byte(output), &result)
	if err != nil {
		t.Fatalf("Output is not valid JSON: %v", err)
	}

	// Verify the content
	if len(result) != 2 {
		t.Errorf("Expected 2 items, got %d", len(result))
	}

	if result[0]["id"] != "1" || result[0]["name"] != "server1" {
		t.Errorf("First item mismatch: expected id=1,name=server1, got id=%v,name=%v", result[0]["id"], result[0]["name"])
	}

	if result[1]["id"] != "2" || result[1]["name"] != "server2" {
		t.Errorf("Second item mismatch: expected id=2,name=server2, got id=%v,name=%v", result[1]["id"], result[1]["name"])
	}
}

func TestPrintJSONEmptySlice(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	defer func() {
		os.Stdout = oldStdout
	}()

	// Test with empty slice
	payload := []map[string]any{}

	err := PrintJSON(payload)
	if err != nil {
		t.Fatalf("PrintJSON failed: %v", err)
	}

	w.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Should output "[]"
	expected := "[]\n"
	if output != expected {
		t.Errorf("Expected '%s', got '%s'", expected, output)
	}
}

func TestPrintJSONNilSlice(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	defer func() {
		os.Stdout = oldStdout
	}()

	// Test with nil slice
	var payload []map[string]any

	err := PrintJSON(payload)
	if err != nil {
		t.Fatalf("PrintJSON failed: %v", err)
	}

	w.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Should output "null"
	expected := "null\n"
	if output != expected {
		t.Errorf("Expected '%s', got '%s'", expected, output)
	}
}
