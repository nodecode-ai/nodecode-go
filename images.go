package nodecode

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
)

// ImageGenerationRequest is the request payload for POST /v1/images/generations.
// If Model is empty, [Client.GenerateImage] defaults to [ModelImageV1].
// ResponseFormat defaults to "b64_json", which is how Image v1 returns images.
// See https://nodecode.ai/docs/models for Image v1 details.
type ImageGenerationRequest struct {
	Model          string `json:"model"`
	Prompt         string `json:"prompt"`
	Size           string `json:"size,omitempty"`
	N              int    `json:"n,omitempty"`
	ResponseFormat string `json:"response_format,omitempty"`
	Seed           *int   `json:"seed,omitempty"`
}

// ImageGenerationResponse is the response from POST /v1/images/generations.
type ImageGenerationResponse struct {
	Created int64            `json:"created"`
	Data    []GeneratedImage `json:"data"`
}

// GeneratedImage is one image item returned by [Client.GenerateImage].
type GeneratedImage struct {
	B64JSON       string `json:"b64_json,omitempty"`
	URL           string `json:"url,omitempty"`
	RevisedPrompt string `json:"revised_prompt,omitempty"`
}

// DecodeBytes base64-decodes B64JSON into raw image bytes.
func (g GeneratedImage) DecodeBytes() ([]byte, error) {
	if g.B64JSON == "" {
		return nil, fmt.Errorf("nodecode: image has empty b64_json")
	}
	b, err := base64.StdEncoding.DecodeString(g.B64JSON)
	if err != nil {
		return nil, fmt.Errorf("nodecode: decode image b64_json: %w", err)
	}
	return b, nil
}

// GenerateImage sends POST /v1/images/generations using [ModelImageV1] by default.
func (c *Client) GenerateImage(ctx context.Context, req ImageGenerationRequest) (*ImageGenerationResponse, error) {
	if req.Model == "" {
		req.Model = ModelImageV1
	}
	if req.ResponseFormat == "" {
		req.ResponseFormat = "b64_json"
	}

	var out ImageGenerationResponse
	if err := c.doJSON(ctx, http.MethodPost, "/images/generations", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
