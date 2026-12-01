package nodecode

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ModelList is the response from GET /v1/models.
// Public requests (without an API key) list all public models along with
// live pricing and agent onboarding links. See https://nodecode.ai/docs/pricing.
type ModelList struct {
	Object     string           `json:"object"`
	Data       []Model          `json:"data"`
	Onboarding *OnboardingLinks `json:"onboarding,omitempty"`
}

// Model describes one hosted model on the Nodecode API.
type Model struct {
	ID              string        `json:"id"`
	Object          string        `json:"object"`
	Created         int64         `json:"created"`
	OwnedBy         string        `json:"owned_by"`
	Name            string        `json:"name,omitempty"`
	Kind            string        `json:"kind,omitempty"`
	ContextLength   *int          `json:"context_length,omitempty"`
	MaxOutputTokens *int          `json:"max_output_tokens,omitempty"`
	Pricing         *ModelPricing `json:"pricing,omitempty"`
}

// ModelPricing reports live per-million-token or per-image pricing.
// See https://nodecode.ai/docs/pricing for weekday and weekend schedules.
type ModelPricing struct {
	InputPerMillion       *float64            `json:"input_per_million,omitempty"`
	CachedInputPerMillion *float64            `json:"cached_input_per_million,omitempty"`
	OutputPerMillion      *float64            `json:"output_per_million,omitempty"`
	PerImage              *float64            `json:"per_image,omitempty"`
	Currency              string              `json:"currency,omitempty"`
	LongContext           *LongContextPricing `json:"long_context,omitempty"`
}

// LongContextPricing describes the cached-input multiplier above OverTokens.
type LongContextPricing struct {
	OverTokens       int     `json:"over_tokens"`
	CachedInputTimes float64 `json:"cached_input_times"`
}

// OnboardingLinks lists discovery and self-serve onboarding URLs published on
// unauthenticated GET /v1/models responses.
type OnboardingLinks struct {
	CoinsURL     string `json:"coins_url,omitempty"`
	ChallengeURL string `json:"challenge_url,omitempty"`
	OrdersURL    string `json:"orders_url,omitempty"`
	OpenAPIURL   string `json:"openapi_url,omitempty"`
	SkillURL     string `json:"skill_url,omitempty"`
	X402KeyURL   string `json:"x402_key_url,omitempty"`
}

// ListModels fetches GET /v1/models with live pricing. Works with or without
// an API key and costs nothing.
func (c *Client) ListModels(ctx context.Context) (*ModelList, error) {
	var out ModelList
	if err := c.doJSON(ctx, http.MethodGet, "/models", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetModel fetches GET /v1/models/{id} for a single model (for example,
// [ModelCyberV1]). Works with or without an API key and costs nothing.
func (c *Client) GetModel(ctx context.Context, modelID string) (*Model, error) {
	if modelID == "" {
		return nil, fmt.Errorf("nodecode: modelID must not be empty")
	}
	var out Model
	path := "/models/" + url.PathEscape(modelID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
