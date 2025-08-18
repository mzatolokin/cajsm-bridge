package config

import (
	"flag"
	"os"
	"testing"
)

func TestParseDefaultValues(t *testing.T) {
	// Reset command line flags and clear any existing flags
	os.Args = []string{"test"}
	// Clear the flag set to avoid conflicts
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	cfg := Parse()

	if cfg.Provider != "hetzner" {
		t.Errorf("Expected default provider 'hetzner', got '%s'", cfg.Provider)
	}

	if cfg.Kind != "servers" {
		t.Errorf("Expected default kind 'servers', got '%s'", cfg.Kind)
	}

	if cfg.MappingFile != "examples/mapping.example.json" {
		t.Errorf("Expected default mapping file 'examples/mapping.example.json', got '%s'", cfg.MappingFile)
	}

	if cfg.CreateJSM {
		t.Error("Expected CreateJSM to be false by default")
	}

	if cfg.DryRun {
		t.Error("Expected DryRun to be false by default")
	}

	if cfg.FirstOnly {
		t.Error("Expected FirstOnly to be false by default")
	}

	if cfg.Debug {
		t.Error("Expected Debug to be false by default")
	}
}

func TestParseWithFlags(t *testing.T) {
	// Set command line arguments and clear any existing flags
	os.Args = []string{
		"test",
		"-provider=aws",
		"-kind=networks",
		"-mapping=custom-mapping.json",
		"-create-jsm",
		"-dry-run",
		"-first-only",
		"-debug",
	}
	// Clear the flag set to avoid conflicts
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	cfg := Parse()

	if cfg.Provider != "aws" {
		t.Errorf("Expected provider 'aws', got '%s'", cfg.Provider)
	}

	if cfg.Kind != "networks" {
		t.Errorf("Expected kind 'networks', got '%s'", cfg.Kind)
	}

	if cfg.MappingFile != "custom-mapping.json" {
		t.Errorf("Expected mapping file 'custom-mapping.json', got '%s'", cfg.MappingFile)
	}

	if !cfg.CreateJSM {
		t.Error("Expected CreateJSM to be true")
	}

	if !cfg.DryRun {
		t.Error("Expected DryRun to be true")
	}

	if !cfg.FirstOnly {
		t.Error("Expected FirstOnly to be true")
	}

	if !cfg.Debug {
		t.Error("Expected Debug to be true")
	}
}
