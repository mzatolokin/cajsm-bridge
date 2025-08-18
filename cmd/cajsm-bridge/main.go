package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"cajsm-bridge/internal/config"
	"cajsm-bridge/internal/jsm"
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
		jsmPayload, err := mapping.BuildJSMPayload(mapCfg, it)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[WARN] mapping: %v\n", err)
			continue
		}
		payload = append(payload, jsmPayload)

		// If first-only flag is set, stop after the first successful object
		if cfg.FirstOnly && len(payload) == 1 {
			fmt.Printf("[INFO] First-only mode: processing only 1 object out of %d total\n", len(items))
			break
		}
	}

	if cfg.DryRun {
		// Preview what would be sent to JSM
		fmt.Printf("[INFO] DRY RUN: Would send %d objects to JSM\n", len(payload))
		fmt.Println("[INFO] DRY RUN: Preview of JSM payload:")
		must(output.PrintJSON(payload))
	} else if cfg.CreateJSM {
		// Create objects in JSM
		jsmClient, err := jsm.New(cfg.Debug)
		must(err)

		fmt.Printf("[INFO] Creating %d objects in JSM\n", len(payload))
		responses, err := jsmClient.CreateObjects(context.Background(), payload)
		must(err)

		fmt.Printf("[INFO] Successfully created %d objects in JSM\n", len(responses))

		// Convert responses to map for JSON output
		var responseData []map[string]any
		for _, resp := range responses {
			responseData = append(responseData, map[string]any{
				"id": resp.ID,
			})
		}
		must(output.PrintJSON(responseData))
	} else {
		// Just print the payload
		must(output.PrintJSON(payload))
	}
}
