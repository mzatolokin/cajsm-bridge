package jsm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"cajsm-bridge/internal/httpx"
)

type Client struct {
	baseURL    string
	workspace  string
	authToken  string
	httpClient *http.Client
	debug      bool
}

type CreateObjectRequest struct {
	ObjectTypeID string            `json:"objectTypeId"`
	Attributes   []ObjectAttribute `json:"attributes"`
}

type ObjectAttribute struct {
	ObjectTypeAttributeID string                 `json:"objectTypeAttributeId"`
	ObjectAttributeValues []ObjectAttributeValue `json:"objectAttributeValues"`
}

type ObjectAttributeValue struct {
	Value interface{} `json:"value"`
}

type CreateObjectResponse struct {
	ID string `json:"id"`
}

func New(debug bool) (*Client, error) {
	baseURL := os.Getenv("JSM_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.atlassian.com/jsm/assets/workspace"
	}

	workspace := os.Getenv("JSM_WORKSPACE")
	if workspace == "" {
		return nil, fmt.Errorf("JSM_WORKSPACE environment variable is required")
	}

	authToken := os.Getenv("JSM_AUTH_TOKEN")
	if authToken == "" {
		return nil, fmt.Errorf("JSM_AUTH_TOKEN environment variable is required")
	}

	return &Client{
		baseURL:   baseURL,
		workspace: workspace,
		authToken: authToken,
		debug:     debug,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: httpx.NewRetryTransport(http.DefaultTransport, httpx.RetryPolicy{
				Max:        3,
				BackoffSec: 1.0,
				RetryOn:    []int{429, 502, 503, 504},
			}),
		},
	}, nil
}

func (c *Client) CreateObject(ctx context.Context, payload map[string]interface{}) (*CreateObjectResponse, error) {
	url := fmt.Sprintf("%s/%s/v1/object/create", c.baseURL, c.workspace)

	jsonData, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Log the exact payload being sent if debug is enabled
	if c.debug {
		fmt.Printf("[DEBUG] Sending payload to JSM:\n%s\n", string(jsonData))
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Basic "+c.authToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var errorBody map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&errorBody)
		return nil, fmt.Errorf("JSM API error %d: %v", resp.StatusCode, errorBody)
	}

	var response CreateObjectResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &response, nil
}

func (c *Client) CreateObjects(ctx context.Context, payloads []map[string]interface{}) ([]*CreateObjectResponse, error) {
	var responses []*CreateObjectResponse

	for i, payload := range payloads {
		fmt.Printf("[INFO] Creating JSM object %d/%d\n", i+1, len(payloads))

		response, err := c.CreateObject(ctx, payload)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ERROR] Failed to create object %d: %v\n", i+1, err)
			continue
		}

		responses = append(responses, response)
		fmt.Printf("[INFO] Created JSM object with ID: %s\n", response.ID)
	}

	return responses, nil
}
