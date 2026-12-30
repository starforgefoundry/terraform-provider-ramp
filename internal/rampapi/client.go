// Package rampapi is a thin client for the Ramp Developer API v1.
package rampapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

const (
	// DefaultBaseURL is the production Ramp API. The sandbox lives at
	// https://demo-api.ramp.com.
	DefaultBaseURL = "https://api.ramp.com"

	apiPrefix   = "/developer/v1"
	tokenPath   = apiPrefix + "/token"
	maxAttempts = 4
	retryBase   = time.Second
)

// ErrNotFound is returned for any 404 so callers can drop a resource from
// state instead of failing the run.
var ErrNotFound = errors.New("ramp: resource not found")

// Config holds everything needed to talk to Ramp.
type Config struct {
	ClientID     string
	ClientSecret string
	BaseURL      string
	Scopes       []string
	UserAgent    string
}

// Client issues authenticated requests against the Ramp Developer API.
type Client struct {
	http      *http.Client
	baseURL   *url.URL
	userAgent string
}

// New builds a client that mints its own access tokens with the OAuth2
// client-credentials grant and refreshes them as they expire.
//
// Token fetches deliberately hang off context.Background(): the client
// outlives the call that built it, and a token refresh must not be canceled
// by whichever request happened to trigger it.
func New(cfg Config) (*Client, error) {
	base := cfg.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}

	parsed, err := url.Parse(strings.TrimSuffix(base, "/"))
	if err != nil {
		return nil, fmt.Errorf("ramp: invalid base_url %q: %w", base, err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("ramp: base_url %q must be an absolute URL", base)
	}

	oauthCfg := clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     parsed.String() + tokenPath,
		Scopes:       cfg.Scopes,
		AuthStyle:    oauth2.AuthStyleInHeader,
	}

	ua := cfg.UserAgent
	if ua == "" {
		ua = "terraform-provider-ramp"
	}

	tokenCtx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: 60 * time.Second})

	return &Client{
		http:      oauthCfg.Client(tokenCtx),
		baseURL:   parsed,
		userAgent: ua,
	}, nil
}

// APIError carries Ramp's structured error payload so diagnostics can quote
// the machine-readable code alongside the human message.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	ErrorID    string
	Body       string
}

func (e *APIError) Error() string {
	parts := []string{fmt.Sprintf("ramp: HTTP %d", e.StatusCode)}
	if e.Code != "" {
		parts = append(parts, e.Code)
	}
	switch {
	case e.Message != "":
		parts = append(parts, e.Message)
	case e.Body != "":
		parts = append(parts, e.Body)
	}
	if e.ErrorID != "" {
		parts = append(parts, "error_id="+e.ErrorID)
	}
	return strings.Join(parts, ": ")
}

type errorEnvelope struct {
	ErrorV2 struct {
		ErrorCode string `json:"error_code"`
		ErrorID   string `json:"error_id"`
		Message   string `json:"message"`
	} `json:"error_v2"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	Message          string `json:"message"`
}

type request struct {
	method  string
	path    string
	query   url.Values
	headers map[string]string
	body    any
	out     any
}

func (c *Client) do(ctx context.Context, req request) error {
	var payload []byte
	if req.body != nil {
		var err error
		payload, err = json.Marshal(req.body)
		if err != nil {
			return fmt.Errorf("ramp: encoding request body: %w", err)
		}
	}

	endpoint := *c.baseURL
	endpoint.Path = req.path
	if req.query != nil {
		endpoint.RawQuery = req.query.Encode()
	}

	for attempt := 1; ; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, req.method, endpoint.String(), bodyReader(payload))
		if err != nil {
			return fmt.Errorf("ramp: building request: %w", err)
		}
		httpReq.Header.Set("Accept", "application/json")
		httpReq.Header.Set("User-Agent", c.userAgent)
		for name, value := range req.headers {
			httpReq.Header.Set(name, value)
		}
		if payload != nil {
			httpReq.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.http.Do(httpReq)
		if err != nil {
			if attempt < maxAttempts && sleep(ctx, backoff(attempt)) == nil {
				continue
			}
			return fmt.Errorf("ramp: %s %s: %w", req.method, req.path, err)
		}

		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("ramp: reading response: %w", readErr)
		}

		if shouldRetry(resp.StatusCode) && attempt < maxAttempts {
			if sleep(ctx, retryAfter(resp, attempt)) == nil {
				continue
			}
		}

		if resp.StatusCode == http.StatusNotFound {
			return ErrNotFound
		}
		if resp.StatusCode >= 300 {
			return newAPIError(resp.StatusCode, respBody)
		}
		if req.out == nil || len(bytes.TrimSpace(respBody)) == 0 {
			return nil
		}
		if err := json.Unmarshal(respBody, req.out); err != nil {
			return fmt.Errorf("ramp: decoding %s %s response: %w", req.method, req.path, err)
		}
		return nil
	}
}

func bodyReader(payload []byte) io.Reader {
	if payload == nil {
		return nil
	}
	return bytes.NewReader(payload)
}

func newAPIError(status int, body []byte) error {
	apiErr := &APIError{StatusCode: status, Body: strings.TrimSpace(string(body))}

	var env errorEnvelope
	if err := json.Unmarshal(body, &env); err == nil {
		switch {
		case env.ErrorV2.Message != "":
			apiErr.Code = env.ErrorV2.ErrorCode
			apiErr.ErrorID = env.ErrorV2.ErrorID
			apiErr.Message = env.ErrorV2.Message
		case env.ErrorDescription != "":
			apiErr.Code = env.Error
			apiErr.Message = env.ErrorDescription
		case env.Message != "":
			apiErr.Message = env.Message
		}
	}
	return apiErr
}

func shouldRetry(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

func retryAfter(resp *http.Response, attempt int) time.Duration {
	if v := resp.Header.Get("Retry-After"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
			return time.Duration(secs) * time.Second
		}
	}
	return backoff(attempt)
}

func backoff(attempt int) time.Duration {
	return retryBase * time.Duration(1<<(attempt-1))
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
