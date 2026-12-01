package nodecode

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production base URL for the Nodecode inference API.
	// See https://nodecode.ai/docs/cyber for endpoint details and wire formats.
	DefaultBaseURL = "https://api.nodecode.ai/v1"

	// DefaultEnvAPIKey is the environment variable read by NewClient when no
	// explicit key is passed via WithAPIKey.
	DefaultEnvAPIKey = "NODECODE_API_KEY"

	// ModelCyberV1 is Nodecode's abliterated security reasoning model with a
	// 1,048,576-token context window. See https://nodecode.ai/cyber.
	ModelCyberV1 = "nodecode-cyber-v1"

	// ModelDecideV1 is Nodecode's classifier model for structured probability
	// questions over a state (32K context). See https://nodecode.ai/docs/models.
	ModelDecideV1 = "nodecode-decide-v1"

	// ModelImageV1 is Nodecode's image generation model served at
	// POST /v1/images/generations. See https://nodecode.ai/docs/models.
	ModelImageV1 = "nodecode-image-v1"

	defaultUserAgent = "nodecode-go/0.1.0"
)

// Client calls the [Nodecode] inference API (https://api.nodecode.ai/v1).
// A Client is safe for concurrent use by multiple goroutines once constructed.
// Create API keys at https://nodecode.ai/account/keys.
//
// [Nodecode]: https://nodecode.ai/
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// Option configures a [Client] created by [NewClient].
type Option func(*Client)

// WithAPIKey sets the bearer API key (sk-nc-...) sent in the Authorization header.
// If omitted, NewClient falls back to the NODECODE_API_KEY environment variable.
func WithAPIKey(key string) Option {
	return func(c *Client) {
		c.apiKey = strings.TrimSpace(key)
	}
}

// WithBaseURL overrides [DefaultBaseURL] (for proxies, local gateways, or tests).
// Trailing slashes are stripped automatically.
func WithBaseURL(rawURL string) Option {
	return func(c *Client) {
		trimmed := strings.TrimRight(strings.TrimSpace(rawURL), "/")
		if trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient supplies a custom *http.Client for transport, proxy, or timeout control.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithUserAgent overrides the default User-Agent header sent on requests.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimSpace(ua); trimmed != "" {
			c.userAgent = trimmed
		}
	}
}

// NewClient returns a new [Client] configured for [DefaultBaseURL].
// Without [WithAPIKey], it reads NODECODE_API_KEY from the environment.
// Public endpoints such as [Client.ListModels] and [Client.GetModel] work even
// without a key.
func NewClient(opts ...Option) *Client {
	c := &Client{
		apiKey:  strings.TrimSpace(os.Getenv(DefaultEnvAPIKey)),
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
		userAgent: defaultUserAgent,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("nodecode: build request: %w", err)
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	return req, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody, out any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("nodecode: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := c.newRequest(ctx, method, path, bodyReader)
	if err != nil {
		return err
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return decodeAPIError(resp)
	}

	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("nodecode: decode response: %w", err)
	}
	return nil
}
