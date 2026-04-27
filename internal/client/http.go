package client

import (
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"time"
)

// HTTPClient wraps http.Client with retry logic and proxy support
type HTTPClient struct {
	client         *http.Client
	maxRetries     int
	retryDelay     time.Duration
	backoffMult    float64
	userAgent      string
	defaultHeaders map[string]string
}

// ClientConfig contains configuration for HTTPClient
type ClientConfig struct {
	ProxyURL          string
	Timeout           time.Duration
	MaxRetries        int
	RetryDelay        time.Duration
	BackoffMultiplier float64
	UserAgent         string
	DefaultHeaders    map[string]string
}

// NewHTTPClient creates a new HTTP client with proxy and retry support
func NewHTTPClient(config ClientConfig) (*HTTPClient, error) {
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	// Configure proxy if provided
	if config.ProxyURL != "" {
		proxyURL, err := url.Parse(config.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy URL: %w", err)
		}

		transport := &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
			DialContext: (&net.Dialer{
				Timeout:   config.Timeout,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		}
		httpClient.Transport = transport
	} else {
		transport := &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   config.Timeout,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		}
		httpClient.Transport = transport
	}

	// Set defaults
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = 1 * time.Second
	}
	if config.BackoffMultiplier == 0 {
		config.BackoffMultiplier = 2.0
	}
	if config.UserAgent == "" {
		config.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
	}

	if config.DefaultHeaders == nil {
		config.DefaultHeaders = make(map[string]string)
	}

	return &HTTPClient{
		client:         httpClient,
		maxRetries:     config.MaxRetries,
		retryDelay:     config.RetryDelay,
		backoffMult:    config.BackoffMultiplier,
		userAgent:      config.UserAgent,
		defaultHeaders: config.DefaultHeaders,
	}, nil
}

// Request performs an HTTP request with retry logic
func (c *HTTPClient) Request(ctx context.Context, method, targetURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		// Create request
		req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Set User-Agent
		req.Header.Set("User-Agent", c.userAgent)

		// Set default headers
		for key, value := range c.defaultHeaders {
			req.Header.Set(key, value)
		}

		// Override with custom headers
		if headers != nil {
			for key, value := range headers {
				req.Header.Set(key, value)
			}
		}

		// Perform request
		resp, err := c.client.Do(req)

		// Check for retriable errors
		if err != nil {
			lastErr = err

			// Check if error is retriable
			if !isRetriableError(err) {
				return nil, fmt.Errorf("request failed: %w", err)
			}

			// Calculate backoff delay
			delay := c.calculateBackoff(attempt)

			select {
			case <-time.After(delay):
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		// Check status code for retriable responses
		if resp != nil {
			if isRetriableStatus(resp.StatusCode) && attempt < c.maxRetries {
				resp.Body.Close()
				lastErr = fmt.Errorf("retriable status code: %d", resp.StatusCode)

				delay := c.calculateBackoff(attempt)
				select {
				case <-time.After(delay):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}

			// Success - return response
			return resp, nil
		}
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", c.maxRetries, lastErr)
}

// Get performs a GET request
func (c *HTTPClient) Get(ctx context.Context, targetURL string, headers map[string]string) (*http.Response, error) {
	return c.Request(ctx, http.MethodGet, targetURL, nil, headers)
}

// Post performs a POST request
func (c *HTTPClient) Post(ctx context.Context, targetURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	return c.Request(ctx, http.MethodPost, targetURL, body, headers)
}

// calculateBackoff calculates exponential backoff delay
func (c *HTTPClient) calculateBackoff(attempt int) time.Duration {
	if attempt == 0 {
		return 0
	}

	// Exponential backoff: delay * (backoffMult ^ (attempt - 1))
	backoff := time.Duration(float64(c.retryDelay) * math.Pow(c.backoffMult, float64(attempt-1)))

	// Add jitter (±10%)
	jitter := time.Duration(float64(backoff) * 0.1)
	return backoff + jitter
}

// isRetriableError determines if an error is retriable
func isRetriableError(err error) bool {
	if err == nil {
		return false
	}

	// Network errors are retriable
	if _, ok := err.(net.Error); ok {
		return true
	}

	// Context errors are not retriable
	if err == context.Canceled || err == context.DeadlineExceeded {
		return false
	}

	// Check for specific error strings that indicate retriable conditions
	errStr := err.Error()
	switch errStr {
	case "connection refused", "connection reset", "broken pipe", "EOF":
		return true
	}

	return false
}

// isRetriableStatus determines if an HTTP status code is retriable
func isRetriableStatus(statusCode int) bool {
	switch statusCode {
	case
		http.StatusRequestTimeout,      // 408
		http.StatusTooManyRequests,     // 429
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout:      // 504
		return true
	}
	return false
}

// Close closes idle connections
func (c *HTTPClient) Close() {
	if c.client != nil && c.client.Transport != nil {
		if t, ok := c.client.Transport.(*http.Transport); ok {
			t.CloseIdleConnections()
		}
	}
}
