package bagdock

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultBaseURL     = "https://api.bagdock.com/api/v1"
	defaultTimeout     = 30 * time.Second
	defaultMaxRetries  = 3
	maxRetryCap        = 5
	userAgent          = "bagdock-go/0.1.0"
)

type authMode int

const (
	authAPIKey authMode = iota
	authAccessToken
	authClientCredentials
)

type Client struct {
	mode        authMode
	staticToken string
	ts          *tokenSource
	baseURL     string
	maxRetries  int
	httpClient  *http.Client

	Operator    *OperatorService
	Marketplace *MarketplaceService
	Loyalty     *LoyaltyService
}

type ClientOption func(*Client)

func WithBaseURL(u string) ClientOption {
	return func(c *Client) { c.baseURL = u }
}

func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) { c.httpClient.Timeout = d }
}

func WithMaxRetries(n int) ClientOption {
	return func(c *Client) {
		if n > maxRetryCap {
			n = maxRetryCap
		}
		c.maxRetries = n
	}
}

func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) { c.httpClient = hc }
}

// New creates a client authenticated with an API key.
func New(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		mode:        authAPIKey,
		staticToken: apiKey,
		baseURL:     defaultBaseURL,
		maxRetries:  defaultMaxRetries,
		httpClient:  &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.initResources()
	return c
}

// NewWithAccessToken creates a client using an existing OAuth access token.
func NewWithAccessToken(accessToken string, opts ...ClientOption) *Client {
	c := &Client{
		mode:        authAccessToken,
		staticToken: accessToken,
		baseURL:     defaultBaseURL,
		maxRetries:  defaultMaxRetries,
		httpClient:  &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.initResources()
	return c
}

// NewWithClientCredentials creates a client using OAuth2 client credentials.
// Tokens are fetched and cached automatically.
func NewWithClientCredentials(clientID, clientSecret string, scopes []string, endpoints *OAuthEndpoints, opts ...ClientOption) *Client {
	c := &Client{
		mode:       authClientCredentials,
		ts:         newTokenSource(clientID, clientSecret, scopes, endpoints),
		baseURL:    defaultBaseURL,
		maxRetries: defaultMaxRetries,
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.initResources()
	return c
}

func (c *Client) initResources() {
	c.Operator = &OperatorService{client: c}
	c.Marketplace = &MarketplaceService{client: c}
	c.Loyalty = &LoyaltyService{client: c}
}

func (c *Client) resolveToken(ctx context.Context) (string, error) {
	switch c.mode {
	case authAPIKey, authAccessToken:
		return c.staticToken, nil
	case authClientCredentials:
		return c.ts.Token(ctx)
	default:
		return "", fmt.Errorf("bagdock: unknown auth mode")
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any, result any) error {
	u, err := url.JoinPath(c.baseURL, path)
	if err != nil {
		return fmt.Errorf("bagdock: invalid path: %w", err)
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("bagdock: marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	token, err := c.resolveToken(ctx)
	if err != nil {
		return fmt.Errorf("bagdock: resolve token: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return fmt.Errorf("bagdock: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("bagdock: request: %w", err)
	}
	defer resp.Body.Close()

	// On 401 with client credentials, invalidate and retry once
	if resp.StatusCode == 401 && c.mode == authClientCredentials {
		c.ts.Invalidate()
		token, err = c.resolveToken(ctx)
		if err != nil {
			return fmt.Errorf("bagdock: resolve token on retry: %w", err)
		}
		req2, _ := http.NewRequestWithContext(ctx, method, u, bodyReader)
		req2.Header.Set("Authorization", "Bearer "+token)
		req2.Header.Set("Content-Type", "application/json")
		req2.Header.Set("User-Agent", userAgent)
		resp2, err := c.httpClient.Do(req2)
		if err != nil {
			return fmt.Errorf("bagdock: retry request: %w", err)
		}
		defer resp2.Body.Close()
		resp = resp2
	}

	if resp.StatusCode >= 400 {
		var apiErr ApiError
		if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
			return &ApiError{StatusCode: resp.StatusCode, Code: "unknown", Message: resp.Status}
		}
		apiErr.StatusCode = resp.StatusCode
		return &apiErr
	}

	if resp.StatusCode == 204 || result == nil {
		return nil
	}

	return json.NewDecoder(resp.Body).Decode(result)
}
