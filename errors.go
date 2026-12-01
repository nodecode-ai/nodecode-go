package nodecode

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// RefillInfo describes programmatic refill endpoints returned alongside a
// 402 insufficient_balance error. Manual top-ups are also available at
// https://nodecode.ai/account/top-up.
type RefillInfo struct {
	URL          string  `json:"url"`
	Method       string  `json:"method"`
	Auth         string  `json:"auth"`
	BalanceURL   string  `json:"balance_url,omitempty"`
	CoinsURL     string  `json:"coins_url,omitempty"`
	OpenAPIURL   string  `json:"openapi_url,omitempty"`
	X402TopupURL string  `json:"x402_topup_url,omitempty"`
	MinUSD       float64 `json:"min_usd,omitempty"`
}

// APIError is returned whenever the Nodecode API responds with an HTTP 4xx or 5xx status.
// Use errors.As to inspect StatusCode, Code, RequestID, or Refill.
// See https://nodecode.ai/docs/pricing for 402 and 429 behavior.
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Message    string
	Param      string
	RequestID  string
	Refill     *RefillInfo
	RawBody    string
}

func (e *APIError) Error() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("nodecode api error (status %d", e.StatusCode))
	if e.Code != "" {
		parts[0] += ", code " + e.Code
	}
	parts[0] += ")"
	if e.Message != "" {
		parts = append(parts, e.Message)
	} else if e.RawBody != "" {
		parts = append(parts, e.RawBody)
	}
	return strings.Join(parts, ": ")
}

// IsInsufficientBalance reports whether err is a 402 insufficient_balance or
// topup_required response from the Nodecode API.
func IsInsufficientBalance(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode == http.StatusPaymentRequired ||
		apiErr.Code == "insufficient_balance" ||
		apiErr.Code == "topup_required"
}

// IsRateLimited reports whether err is an HTTP 429 response (concurrency or allowance limit).
func IsRateLimited(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests
}

// IsUnauthorized reports whether err is an HTTP 401 authentication failure.
func IsUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized
}

type gateErrorEnvelope struct {
	Error struct {
		Message   string      `json:"message"`
		Type      string      `json:"type"`
		Code      string      `json:"code"`
		Param     string      `json:"param"`
		RequestID string      `json:"request_id"`
		Refill    *RefillInfo `json:"refill"`
	} `json:"error"`
}

type flatErrorEnvelope struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func decodeAPIError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	raw := strings.TrimSpace(string(body))

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		RequestID:  resp.Header.Get("X-Request-Id"),
		RawBody:    raw,
	}

	var nested gateErrorEnvelope
	if err := json.Unmarshal(body, &nested); err == nil &&
		(nested.Error.Message != "" || nested.Error.Code != "" || nested.Error.Type != "") {
		apiErr.Message = nested.Error.Message
		apiErr.Type = nested.Error.Type
		apiErr.Code = nested.Error.Code
		apiErr.Param = nested.Error.Param
		if nested.Error.RequestID != "" {
			apiErr.RequestID = nested.Error.RequestID
		}
		apiErr.Refill = nested.Error.Refill
		return apiErr
	}

	var flat flatErrorEnvelope
	if err := json.Unmarshal(body, &flat); err == nil && (flat.Error != "" || flat.Message != "") {
		apiErr.Code = flat.Error
		apiErr.Message = flat.Message
		return apiErr
	}

	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(resp.StatusCode)
	}
	return apiErr
}
