package hetzner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"cajsm-bridge/internal/httpx"
	"cajsm-bridge/internal/provider"
)

const defaultAPI = "https://api.hetzner.cloud/v1"

type Client struct {
	apiBase string
	token   string
	hc      *http.Client
}

func New() (*Client, error) {
	token := os.Getenv("HETZNER_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("HETZNER_TOKEN is required")
	}
	api := os.Getenv("HETZNER_API")
	if api == "" {
		api = defaultAPI
	}
	return &Client{
		apiBase: api,
		token:   token,
		hc: &http.Client{
			Timeout: 30 * time.Second,
			Transport: httpx.NewRetryTransport(http.DefaultTransport, httpx.RetryPolicy{
				Max:        5,
				BackoffSec: 0.4,
				RetryOn:    []int{429, 502, 503, 504},
			}),
		},
	}, nil
}

func (c *Client) Name() string { return "hetzner" }

type serverList struct {
	Servers []map[string]any `json:"servers"`
	Meta    map[string]any   `json:"meta"`
}

func (c *Client) List(ctx context.Context, kind provider.ResourceKind) ([]map[string]any, error) {
	switch kind {
	case provider.Servers:
		return c.listServers(ctx)
	default:
		return nil, fmt.Errorf("unsupported kind: %s", kind)
	}
}

func (c *Client) listServers(ctx context.Context) ([]map[string]any, error) {
	var all []map[string]any
	page := 1
	perPage := 50

	for {
		req, err := http.NewRequestWithContext(ctx, "GET",
			fmt.Sprintf("%s/servers?page=%d&per_page=%d", c.apiBase, page, perPage), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)

		resp, err := c.hc.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			var body struct {
				Error string `json:"error"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&body)
			return nil, fmt.Errorf("hetzner api %d: %s", resp.StatusCode, body.Error)
		}

		var data serverList
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return nil, err
		}
		all = append(all, data.Servers...)

		if pagination, ok := data.Meta["pagination"].(map[string]any); ok {
			if next, ok := pagination["next_page"].(float64); ok && next > 0 {
				page = int(next)
				continue
			}
		}
		break
	}
	return all, nil
}
