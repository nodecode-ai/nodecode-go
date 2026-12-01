package nodecode

import (
	"context"
	"net/http"
)

// AccountUsage is the response from GET /v1/usage, reporting what the account
// behind an API key has left in plan requests, prepaid balance, and running
// concurrency slots. Calling /v1/usage costs nothing.
// See https://nodecode.ai/docs/pricing and https://nodecode.ai/docs/models.
type AccountUsage struct {
	Object  string      `json:"object"`
	Plan    *PlanUsage  `json:"plan"`
	Balance []Balance   `json:"balance"`
	Pays    string      `json:"pays"`
	House   *HouseUsage `json:"house,omitempty"`
}

// PlanUsage reports active plan request allowance and concurrency utilization.
type PlanUsage struct {
	Name     string  `json:"name"`
	Label    string  `json:"label"`
	Requests int64   `json:"requests"`
	Carried  int64   `json:"carried"`
	Used     float64 `json:"used"`
	Left     float64 `json:"left"`
	ResetsAt string  `json:"resets_at"`
	EndsAt   *string `json:"ends_at"`
	Threads  uint32  `json:"threads"`
	Running  uint32  `json:"running"`
}

// Balance represents a prepaid credit balance in one currency, stored in
// micro-units (1,000,000 micros = 1.00 unit of Currency).
type Balance struct {
	Currency string `json:"currency"`
	Micros   int64  `json:"micros"`
}

// Amount returns the balance in major currency units (e.g. dollars or euros).
func (b Balance) Amount() float64 {
	return float64(b.Micros) / 1_000_000.0
}

// HouseUsage reports concurrency limits on internal/house keys.
type HouseUsage struct {
	Threads uint32 `json:"threads"`
	Running uint32 `json:"running"`
}

// Usage fetches GET /v1/usage for the configured API key. Costs nothing.
func (c *Client) Usage(ctx context.Context) (*AccountUsage, error) {
	var out AccountUsage
	if err := c.doJSON(ctx, http.MethodGet, "/usage", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
