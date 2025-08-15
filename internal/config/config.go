package config

import "flag"

type Config struct {
	Provider    string // hetzner, aws, ...
	Kind        string // servers, ...
	MappingFile string
}

func Parse() Config {
	var cfg Config
	flag.StringVar(&cfg.Provider, "provider", "hetzner", "cloud provider (hetzner, ...)")
	flag.StringVar(&cfg.Kind, "kind", "servers", "resource kind (servers)")
	flag.StringVar(&cfg.MappingFile, "mapping", "examples/mapping.example.json", "path to mapping config")
	flag.Parse()
	return cfg
}
