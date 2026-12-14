package utils

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
)

type ReliableHTTPClient struct {
	client *http.Client
	cb     *gobreaker.CircuitBreaker
}

func NewReliableHTTPClient() *ReliableHTTPClient {
	st := gobreaker.Settings{
		Name:        "AisHealth-External-Bridge",
		MaxRequests: 5,
		Interval:    10 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 10 && failureRatio > 0.5
		},
	}

	return &ReliableHTTPClient{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
		cb: gobreaker.NewCircuitBreaker(st),
	}
}

func (r *ReliableHTTPClient) ExecuteDo(ctx context.Context, req *http.Request) (*http.Response, error) {
	req = req.WithContext(ctx)

	body, err := r.cb.Execute(func() (interface{}, error) {
		resp, err := r.client.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode >= http.StatusInternalServerError {
			_ = resp.Body.Close()
			return nil, errors.New("external_server_error_5xx")
		}

		return resp, nil
	})

	if err != nil {
		if errors.Is(err, gobreaker.ErrOpenState) {
			return nil, errors.New("circuit_breaker_tripped: external bridge is currently unavailable")
		}
		return nil, err
	}

	return body.(*http.Response), nil
}
