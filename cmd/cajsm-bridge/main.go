package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"cajsm-bridge/internal/config"
	"cajsm-bridge/internal/mapping"
	"cajsm-bridge/internal/output"
	"cajsm-bridge/internal/provider"
	"cajsm-bridge/internal/provider/hetzner"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "[ERROR]", err)
		os.Exit(2)
	}
}

func selectProvider(name string) (provider.Provider, error) {
	switch strings.ToLower(name) {
	case "hetzner":
		return hetzner.New()
	default:
		return nil, fmt.Errorf("unknown provider: %s", name)
	}
}

func parseKind(s string) (provider.ResourceKind, error) {
	switch strings.ToLower(s) {
	case "servers":
		return provider.Servers, nil
	default:
		return "", fmt.Errorf("unknown kind: %s", s)
	}
}

func main() {
	cfg := config.Parse()

	kind, err := parseKind(cfg.Kind)
	must(err)

	p, err := selectProvider(cfg.Provider)
	must(err)

	fmt.Printf("[INFO] provider=%s kind=%s\n", p.Name(), kind)
	items, err := p.List(context.Background(), kind)
	must(err)
	fmt.Printf("[INFO] fetched %d items\n", len(items))

	mapCfg, err := mapping.Load(cfg.MappingFile)
	must(err)

	var payload []map[string]any
	for _, it := range items {
		attrs, err := mapping.BuildAttributes(mapCfg, it)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[WARN] mapping: %v\n", err)
			continue
		}
		payload = append(payload, attrs)
	}

	must(output.PrintJSON(payload))
}
