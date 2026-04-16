package bagdock

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultIssuer         = "https://api.bagdock.com"
	deviceCodeGrantType   = "urn:ietf:params:oauth:grant-type:device_code"
)

// OAuthEndpoints allows overriding default endpoint URLs.
type OAuthEndpoints struct {
	Issuer                  string
	TokenEndpoint           string
	AuthorizeEndpoint       string
	DeviceAuthorizeEndpoint string
	RevokeEndpoint          string
	IntrospectEndpoint      string
	UserinfoEndpoint        string
}

func (e *OAuthEndpoints) resolve(suffix, override string) string {
	if override != "" {
		return override
	}
	issuer := e.Issuer
	if issuer == "" {
		issuer = defaultIssuer
	}
	return strings.TrimRight(issuer, "/") + suffix
}

func (e *OAuthEndpoints) token() string           { return e.resolve("/oauth2/token", e.TokenEndpoint) }
func (e *OAuthEndpoints) authorize() string        { return e.resolve("/oauth2/authorize", e.AuthorizeEndpoint) }
func (e *OAuthEndpoints) deviceAuth() string       { return e.resolve("/oauth2/device/authorize", e.DeviceAuthorizeEndpoint) }
func (e *OAuthEndpoints) revoke() string           { return e.resolve("/oauth2/token/revoke", e.RevokeEndpoint) }
func (e *OAuthEndpoints) introspect() string       { return e.resolve("/oauth2/token/introspect", e.IntrospectEndpoint) }
func (e *OAuthEndpoints) userinfo() string         { return e.resolve("/oauth2/userinfo", e.UserinfoEndpoint) }

// PKCEPair holds a PKCE code verifier and its SHA-256 challenge.
type PKCEPair struct {
	CodeVerifier  string
	CodeChallenge string
}

// TokenResponse represents a successful OAuth2 token response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// DeviceAuthResponse represents the device authorization response.
type DeviceAuthResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete,omitempty"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// OAuthError is returned for OAuth-specific failures.
type OAuthError struct {
	ErrorCode   string `json:"error"`
	Description string `json:"error_description"`
	StatusCode  int    `json:"-"`
}

func (e *OAuthError) Error() string {
	return fmt.Sprintf("bagdock oauth: %s — %s (HTTP %d)", e.ErrorCode, e.Description, e.StatusCode)
}

// GeneratePKCE creates a cryptographic PKCE pair using SHA-256.
func GeneratePKCE() (*PKCEPair, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("bagdock: generate pkce: %w", err)
	}
	verifier := base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(h[:])
	return &PKCEPair{CodeVerifier: verifier, CodeChallenge: challenge}, nil
}

// BuildAuthorizeURL constructs an authorization URL for the code+PKCE flow.
func BuildAuthorizeURL(clientID, redirectURI, codeChallenge string, scope, state string, endpoints *OAuthEndpoints) string {
	ep := endpoints
	if ep == nil {
		ep = &OAuthEndpoints{}
	}
	params := url.Values{
		"client_id":             {clientID},
		"redirect_uri":         {redirectURI},
		"response_type":        {"code"},
		"code_challenge":       {codeChallenge},
		"code_challenge_method": {"S256"},
	}
	if scope != "" {
		params.Set("scope", scope)
	}
	if state != "" {
		params.Set("state", state)
	}
	return ep.authorize() + "?" + params.Encode()
}

func postForm(ctx context.Context, endpoint string, data url.Values) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	_ = json.Unmarshal(body, &result)

	if resp.StatusCode >= 400 {
		oauthErr := &OAuthError{StatusCode: resp.StatusCode}
		if e, ok := result["error"].(string); ok {
			oauthErr.ErrorCode = e
		}
		if d, ok := result["error_description"].(string); ok {
			oauthErr.Description = d
		}
		if oauthErr.Description == "" {
			oauthErr.Description = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, oauthErr
	}
	return result, nil
}

func toTokenResponse(m map[string]interface{}) *TokenResponse {
	t := &TokenResponse{}
	if v, ok := m["access_token"].(string); ok {
		t.AccessToken = v
	}
	if v, ok := m["token_type"].(string); ok {
		t.TokenType = v
	}
	if v, ok := m["expires_in"].(float64); ok {
		t.ExpiresIn = int(v)
	}
	if v, ok := m["refresh_token"].(string); ok {
		t.RefreshToken = v
	}
	if v, ok := m["id_token"].(string); ok {
		t.IDToken = v
	}
	if v, ok := m["scope"].(string); ok {
		t.Scope = v
	}
	return t
}

// ExchangeCode exchanges an authorization code for tokens.
func ExchangeCode(ctx context.Context, clientID, code, redirectURI, codeVerifier string, clientSecret string, endpoints *OAuthEndpoints) (*TokenResponse, error) {
	ep := endpoints
	if ep == nil {
		ep = &OAuthEndpoints{}
	}
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"code_verifier": {codeVerifier},
	}
	if clientSecret != "" {
		data.Set("client_secret", clientSecret)
	}
	m, err := postForm(ctx, ep.token(), data)
	if err != nil {
		return nil, err
	}
	return toTokenResponse(m), nil
}

// RefreshToken exchanges a refresh token for new tokens.
func RefreshToken(ctx context.Context, clientID, refreshToken string, clientSecret string, endpoints *OAuthEndpoints) (*TokenResponse, error) {
	ep := endpoints
	if ep == nil {
		ep = &OAuthEndpoints{}
	}
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {refreshToken},
	}
	if clientSecret != "" {
		data.Set("client_secret", clientSecret)
	}
	m, err := postForm(ctx, ep.token(), data)
	if err != nil {
		return nil, err
	}
	return toTokenResponse(m), nil
}

// RevokeToken revokes an access or refresh token.
func RevokeToken(ctx context.Context, token, tokenTypeHint string, endpoints *OAuthEndpoints) error {
	ep := endpoints
	if ep == nil {
		ep = &OAuthEndpoints{}
	}
	data := url.Values{"token": {token}}
	if tokenTypeHint != "" {
		data.Set("token_type_hint", tokenTypeHint)
	}
	_, err := postForm(ctx, ep.revoke(), data)
	return err
}

// DeviceAuthorize starts the device authorization flow.
func DeviceAuthorize(ctx context.Context, clientID, scope string, endpoints *OAuthEndpoints) (*DeviceAuthResponse, error) {
	ep := endpoints
	if ep == nil {
		ep = &OAuthEndpoints{}
	}
	data := url.Values{"client_id": {clientID}}
	if scope != "" {
		data.Set("scope", scope)
	}
	m, err := postForm(ctx, ep.deviceAuth(), data)
	if err != nil {
		return nil, err
	}
	resp := &DeviceAuthResponse{}
	b, _ := json.Marshal(m)
	_ = json.Unmarshal(b, resp)
	return resp, nil
}

// PollDeviceToken polls the token endpoint for a device code grant.
func PollDeviceToken(ctx context.Context, clientID, deviceCode string, interval, timeout int, endpoints *OAuthEndpoints) (*TokenResponse, error) {
	ep := endpoints
	if ep == nil {
		ep = &OAuthEndpoints{}
	}
	if interval <= 0 {
		interval = 5
	}
	if timeout <= 0 {
		timeout = 600
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	pollInterval := time.Duration(interval) * time.Second

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}
		data := url.Values{
			"grant_type":  {deviceCodeGrantType},
			"client_id":   {clientID},
			"device_code": {deviceCode},
		}
		m, err := postForm(ctx, ep.token(), data)
		if err != nil {
			if oErr, ok := err.(*OAuthError); ok {
				if oErr.ErrorCode == "authorization_pending" {
					continue
				}
				if oErr.ErrorCode == "slow_down" {
					pollInterval += 5 * time.Second
					continue
				}
			}
			return nil, err
		}
		return toTokenResponse(m), nil
	}
	return nil, &OAuthError{ErrorCode: "expired_token", Description: "Device authorization timed out", StatusCode: 408}
}

// tokenSource manages client-credentials tokens internally.
type tokenSource struct {
	mu           sync.Mutex
	clientID     string
	clientSecret string
	scopes       []string
	endpoints    *OAuthEndpoints
	accessToken  string
	expiresAt    time.Time
}

func newTokenSource(clientID, clientSecret string, scopes []string, endpoints *OAuthEndpoints) *tokenSource {
	if endpoints == nil {
		endpoints = &OAuthEndpoints{}
	}
	return &tokenSource{
		clientID:     clientID,
		clientSecret: clientSecret,
		scopes:       scopes,
		endpoints:    endpoints,
	}
}

func (ts *tokenSource) Token(ctx context.Context) (string, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.accessToken != "" && time.Now().Before(ts.expiresAt) {
		return ts.accessToken, nil
	}
	return ts.fetchLocked(ctx)
}

func (ts *tokenSource) Invalidate() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.accessToken = ""
	ts.expiresAt = time.Time{}
}

func (ts *tokenSource) fetchLocked(ctx context.Context) (string, error) {
	data := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {ts.clientID},
		"client_secret": {ts.clientSecret},
	}
	if len(ts.scopes) > 0 {
		data.Set("scope", strings.Join(ts.scopes, " "))
	}
	m, err := postForm(ctx, ts.endpoints.token(), data)
	if err != nil {
		return "", err
	}
	t := toTokenResponse(m)
	ts.accessToken = t.AccessToken
	ts.expiresAt = time.Now().Add(time.Duration(t.ExpiresIn-60) * time.Second)
	return ts.accessToken, nil
}
