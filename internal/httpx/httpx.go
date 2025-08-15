package httpx

import (
	"math"
	"net/http"
	"time"
)

type RetryPolicy struct {
	Max        int
	BackoffSec float64
	RetryOn    []int // HTTP status codes for retry
}

type retryTransport struct {
	base   http.RoundTripper
	policy RetryPolicy
}

func NewRetryTransport(base http.RoundTripper, p RetryPolicy) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	if p.Max <= 0 {
		p.Max = 3
	}
	if p.BackoffSec <= 0 {
		p.BackoffSec = 0.2
	}
	return &retryTransport{base: base, policy: p}
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	for attempt := 1; attempt <= t.policy.Max; attempt++ {
		resp, err = t.base.RoundTrip(req)
		// network errors → retry
		if err != nil {
			if attempt == t.policy.Max {
				return resp, err
			}
			sleep(attempt, t.policy.BackoffSec)
			continue
		}

		// status codes for retries
		retryable := false
		for _, s := range t.policy.RetryOn {
			if resp.StatusCode == s {
				retryable = true
				break
			}
		}
		if !retryable {
			return resp, nil
		}
		if attempt == t.policy.Max {
			return resp, nil
		}
		_ = resp.Body.Close()
		sleep(attempt, t.policy.BackoffSec)
	}
	return resp, err
}

func sleep(attempt int, base float64) {
	sec := base * math.Pow(2, float64(attempt-1))
	time.Sleep(time.Duration(sec * float64(time.Second)))
}
