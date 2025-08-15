package provider

import "context"

// Resource types to extend further (servers, networks, volumes)
type ResourceKind string

const (
	Servers ResourceKind = "servers"
	// Networks ResourceKind = "networks"
	// Volumes  ResourceKind = "volumes"
)

// Unified cloud provider interface.
// Returns a slice of "raw" map[string]any — mapping will handle transformation.
type Provider interface {
	List(ctx context.Context, kind ResourceKind) ([]map[string]any, error)
	Name() string
}
