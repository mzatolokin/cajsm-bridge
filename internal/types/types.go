package types

// Asset represents a cloud resource
type Asset struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Region     string            `json:"region"`
	Status     string            `json:"status"`
	CreatedAt  string            `json:"created_at"`
	UpdatedAt  string            `json:"updated_at"`
	Attributes map[string]string `json:"attributes"`
	Tags       map[string]string `json:"tags"`
}
