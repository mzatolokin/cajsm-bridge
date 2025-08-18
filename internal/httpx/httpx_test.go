package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewRetryTransport(t *testing.T) {
	policy := RetryPolicy{
		Max:        3,
		BackoffSec: 0.1,
		RetryOn:    []int{429, 502, 503, 504},
	}

	transport := NewRetryTransport(nil, policy)
	if transport == nil {
		t.Fatal("Expected non-nil transport")
	}

	// Test with custom base transport
	customTransport := &http.Transport{}
	transport = NewRetryTransport(customTransport, policy)
	if transport == nil {
		t.Fatal("Expected non-nil transport")
	}
}

func TestNewRetryTransportDefaults(t *testing.T) {
	// Test with zero values - should use defaults
	policy := RetryPolicy{}

	transport := NewRetryTransport(nil, policy)
	if transport == nil {
		t.Fatal("Expected non-nil transport")
	}
}

func TestRetryTransportSuccess(t *testing.T) {
	// Create a test server that returns success immediately
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))
	defer server.Close()

	policy := RetryPolicy{
		Max:        3,
		BackoffSec: 0.01, // Short backoff for testing
		RetryOn:    []int{429, 502, 503, 504},
	}

	transport := NewRetryTransport(nil, policy)
	client := &http.Client{Transport: transport}

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestRetryTransportRetryOnError(t *testing.T) {
	attempts := 0
	// Create a test server that fails twice then succeeds
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts <= 2 {
			w.WriteHeader(502) // Bad Gateway
		} else {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	policy := RetryPolicy{
		Max:        3,
		BackoffSec: 0.01, // Short backoff for testing
		RetryOn:    []int{429, 502, 503, 504},
	}

	transport := NewRetryTransport(nil, policy)
	client := &http.Client{Transport: transport}

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestRetryTransportMaxRetries(t *testing.T) {
	attempts := 0
	// Create a test server that always returns 502
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(502) // Bad Gateway
	}))
	defer server.Close()

	policy := RetryPolicy{
		Max:        2,
		BackoffSec: 0.01, // Short backoff for testing
		RetryOn:    []int{429, 502, 503, 504},
	}

	transport := NewRetryTransport(nil, policy)
	client := &http.Client{Transport: transport}

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 502 {
		t.Errorf("Expected status 502, got %d", resp.StatusCode)
	}

	if attempts != 2 {
		t.Errorf("Expected 2 attempts, got %d", attempts)
	}
}

func TestRetryTransportNonRetryableStatus(t *testing.T) {
	attempts := 0
	// Create a test server that returns 404 (not retryable)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	policy := RetryPolicy{
		Max:        3,
		BackoffSec: 0.01,
		RetryOn:    []int{429, 502, 503, 504},
	}

	transport := NewRetryTransport(nil, policy)
	client := &http.Client{Transport: transport}

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", resp.StatusCode)
	}

	if attempts != 1 {
		t.Errorf("Expected 1 attempt, got %d", attempts)
	}
}

func TestSleep(t *testing.T) {
	start := time.Now()
	sleep(1, 0.01) // 0.01 seconds
	duration := time.Since(start)

	if duration < 5*time.Millisecond {
		t.Errorf("Expected sleep duration >= 5ms, got %v", duration)
	}
}
