package config

import "flag"

type Config struct {
	Provider    string // hetzner, aws, ...
	Kind        string // servers, ...
	MappingFile string
	CreateJSM   bool // whether to create objects in JSM
	DryRun      bool // preview what would be sent to JSM
	FirstOnly   bool // create only the first object (for testing)
	Debug       bool // enable debug logging
}

func Parse() Config {
	var cfg Config
	flag.StringVar(&cfg.Provider, "provider", "hetzner", "cloud provider (hetzner, ...)")
	flag.StringVar(&cfg.Kind, "kind", "servers", "resource kind (servers)")
	flag.StringVar(&cfg.MappingFile, "mapping", "examples/mapping.example.json", "path to mapping config")
	flag.BoolVar(&cfg.CreateJSM, "create-jsm", false, "create objects in JSM")
	flag.BoolVar(&cfg.DryRun, "dry-run", false, "preview what would be sent to JSM")
	flag.BoolVar(&cfg.FirstOnly, "first-only", false, "create only the first object (for testing)")
	flag.BoolVar(&cfg.Debug, "debug", false, "enable debug logging")
	flag.Parse()
	return cfg
}
