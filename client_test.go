package nodecode_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nodecode-ai/nodecode-go"
)

func TestChatCompletion_ReasoningAndCachedUsage(t *testing.T) {
	var gotAuth, gotPath string
	var gotReq nodecode.ChatCompletionRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-123",
			"object": "chat.completion",
			"created": 1764565200,
			"model": "nodecode-cyber-v1",
			"choices": [{
				"index": 0,
				"message": {
					"role": "assistant",
					"reasoning": "Check banner and service versions first.",
					"content": "1. Banner grab 22/tcp.\n2. Inspect HTTP headers on 8080/tcp."
				},
				"finish_reason": "stop"
			}],
			"usage": {
				"prompt_tokens": 1200,
				"completion_tokens": 80,
				"total_tokens": 1280,
				"prompt_tokens_details": {"cached_tokens": 1000},
				"completion_tokens_details": {"reasoning_tokens": 42}
			}
		}`))
	}))
	defer srv.Close()

	client := nodecode.NewClient(
		nodecode.WithAPIKey("sk-nc-test-key"),
		nodecode.WithBaseURL(srv.URL+"/v1"),
	)

	resp, err := client.ChatCompletion(context.Background(), nodecode.ChatCompletionRequest{
		Messages: []nodecode.Message{
			{Role: nodecode.RoleUser, Content: "22/tcp and 8080/tcp are open."},
		},
		MaxTokens: 600,
	})
	if err != nil {
		t.Fatalf("ChatCompletion error: %v", err)
	}

	if gotAuth != "Bearer sk-nc-test-key" {
		t.Fatalf("auth = %q, want Bearer sk-nc-test-key", gotAuth)
	}
	if gotPath != "/v1/chat/completions" {
		t.Fatalf("path = %q, want /v1/chat/completions", gotPath)
	}
	if gotReq.Model != nodecode.ModelCyberV1 {
		t.Fatalf("default model = %q, want %q", gotReq.Model, nodecode.ModelCyberV1)
	}
	if len(resp.Choices) != 1 {
		t.Fatalf("choices len = %d, want 1", len(resp.Choices))
	}
	msg := resp.Choices[0].Message
	if msg.ReasoningText() != "Check banner and service versions first." {
		t.Fatalf("reasoning = %q", msg.ReasoningText())
	}
	if resp.Usage == nil || resp.Usage.PromptTokensDetails == nil || resp.Usage.PromptTokensDetails.CachedTokens != 1000 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if resp.Usage.CompletionTokensDetails == nil || resp.Usage.CompletionTokensDetails.ReasoningTokens != 42 {
		t.Fatalf("unexpected completion details: %+v", resp.Usage)
	}
}

func TestMessageReasoningFallback(t *testing.T) {
	m := nodecode.Message{ReasoningContent: "alt reasoning"}
	if got := m.ReasoningText(); got != "alt reasoning" {
		t.Fatalf("got %q, want alt reasoning", got)
	}
	d := nodecode.ChunkDelta{ReasoningContent: "chunk alt"}
	if got := d.ReasoningText(); got != "chunk alt" {
		t.Fatalf("got %q, want chunk alt", got)
	}
}

func TestChatCompletionStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req nodecode.ChatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		if !req.Stream {
			t.Fatalf("expected stream=true")
		}
		if req.StreamOptions == nil || !req.StreamOptions.IncludeUsage {
			t.Fatalf("expected include_usage=true by default")
		}

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		events := []string{
			`: keep-alive`,
			`data: {"id":"c1","object":"chat.completion.chunk","model":"nodecode-cyber-v1","choices":[{"index":0,"delta":{"role":"assistant","reasoning":"think "}}]}`,
			`data: {"id":"c1","object":"chat.completion.chunk","model":"nodecode-cyber-v1","choices":[{"index":0,"delta":{"content":"hello "}}]}`,
			`data: {"id":"c1","object":"chat.completion.chunk","model":"nodecode-cyber-v1","choices":[{"index":0,"delta":{"content":"world"},"finish_reason":"stop"}]}`,
			`data: {"id":"c1","object":"chat.completion.chunk","model":"nodecode-cyber-v1","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`,
			`data: [DONE]`,
		}
		for _, ev := range events {
			fmt.Fprint(w, ev+"\n\n")
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer srv.Close()

	client := nodecode.NewClient(
		nodecode.WithAPIKey("sk-nc-test-key"),
		nodecode.WithBaseURL(srv.URL+"/v1"),
	)

	stream, err := client.ChatCompletionStream(context.Background(), nodecode.ChatCompletionRequest{
		Messages: []nodecode.Message{{Role: nodecode.RoleUser, Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatCompletionStream error: %v", err)
	}
	defer stream.Close()

	var reasoning, content string
	var finalUsage *nodecode.TokenUsage
	for stream.Next() {
		ch := stream.Chunk()
		for _, choice := range ch.Choices {
			reasoning += choice.Delta.ReasoningText()
			content += choice.Delta.Content
		}
		if ch.Usage != nil {
			finalUsage = ch.Usage
		}
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream.Err: %v", err)
	}
	if reasoning != "think " {
		t.Fatalf("reasoning = %q, want %q", reasoning, "think ")
	}
	if content != "hello world" {
		t.Fatalf("content = %q, want %q", content, "hello world")
	}
	if finalUsage == nil || finalUsage.TotalTokens != 15 {
		t.Fatalf("finalUsage = %+v, want total_tokens=15", finalUsage)
	}
}

func TestListAndGetModels_NoAuthRequired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Fatalf("expected empty auth, got %q", auth)
		}
		switch r.URL.Path {
		case "/v1/models":
			_, _ = w.Write([]byte(`{
				"object": "list",
				"data": [{
					"id": "nodecode-cyber-v1",
					"object": "model",
					"created": 0,
					"owned_by": "nodecode",
					"name": "Cyber v1 (security model)",
					"kind": "chat",
					"context_length": 1048576,
					"max_output_tokens": 131072,
					"pricing": {
						"input_per_million": 0.33,
						"cached_input_per_million": 0.009,
						"output_per_million": 1.32,
						"currency": "usd",
						"long_context": {"over_tokens": 262144, "cached_input_times": 4}
					}
				}]
			}`))
		case "/v1/models/nodecode-cyber-v1":
			_, _ = w.Write([]byte(`{
				"id": "nodecode-cyber-v1",
				"object": "model",
				"owned_by": "nodecode",
				"context_length": 1048576
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	t.Setenv(nodecode.DefaultEnvAPIKey, "")
	client := nodecode.NewClient(nodecode.WithBaseURL(srv.URL + "/v1"))

	list, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels error: %v", err)
	}
	if len(list.Data) != 1 || list.Data[0].ID != nodecode.ModelCyberV1 {
		t.Fatalf("unexpected model list: %+v", list)
	}
	if list.Data[0].Pricing == nil || *list.Data[0].Pricing.CachedInputPerMillion != 0.009 {
		t.Fatalf("unexpected pricing: %+v", list.Data[0].Pricing)
	}

	m, err := client.GetModel(context.Background(), nodecode.ModelCyberV1)
	if err != nil {
		t.Fatalf("GetModel error: %v", err)
	}
	if m.ID != nodecode.ModelCyberV1 || m.ContextLength == nil || *m.ContextLength != 1048576 {
		t.Fatalf("unexpected model: %+v", m)
	}
}

func TestUsageAndBalance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"object": "usage",
			"plan": null,
			"balance": [{"currency": "eur", "micros": 12400000}],
			"pays": "balance"
		}`))
	}))
	defer srv.Close()

	client := nodecode.NewClient(
		nodecode.WithAPIKey("sk-nc-test-key"),
		nodecode.WithBaseURL(srv.URL+"/v1"),
	)
	u, err := client.Usage(context.Background())
	if err != nil {
		t.Fatalf("Usage error: %v", err)
	}
	if u.Pays != "balance" || len(u.Balance) != 1 || u.Balance[0].Amount() != 12.4 {
		t.Fatalf("unexpected usage: %+v", u)
	}
}

func TestGenerateImage(t *testing.T) {
	rawPNG := []byte{0x89, 0x50, 0x4e, 0x47}
	b64 := base64.StdEncoding.EncodeToString(rawPNG)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req nodecode.ImageGenerationRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if req.Model != nodecode.ModelImageV1 || req.ResponseFormat != "b64_json" {
			t.Fatalf("unexpected defaults: %+v", req)
		}
		_, _ = fmt.Fprintf(w, `{"created":1764565200,"data":[{"b64_json":%q}]}`, b64)
	}))
	defer srv.Close()

	client := nodecode.NewClient(nodecode.WithAPIKey("sk-nc-k"), nodecode.WithBaseURL(srv.URL+"/v1"))
	res, err := client.GenerateImage(context.Background(), nodecode.ImageGenerationRequest{
		Prompt: "minimal white lighthouse",
	})
	if err != nil {
		t.Fatalf("GenerateImage error: %v", err)
	}
	decoded, err := res.Data[0].DecodeBytes()
	if err != nil || string(decoded) != string(rawPNG) {
		t.Fatalf("decoded = %x, err = %v", decoded, err)
	}
}

func TestAPIError_402InsufficientBalanceWithRefill(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{
			"error": {
				"message": "Balance is empty. Top up at https://nodecode.ai/account/top-up",
				"type": "billing_error",
				"code": "insufficient_balance",
				"request_id": "req-abc",
				"refill": {
					"url": "https://nodecode.ai/api/v1/agent/topups/crypto",
					"method": "POST",
					"auth": "bearer_api_key",
					"min_usd": 5
				}
			}
		}`))
	}))
	defer srv.Close()

	client := nodecode.NewClient(nodecode.WithAPIKey("sk-nc-k"), nodecode.WithBaseURL(srv.URL+"/v1"))
	_, err := client.ChatCompletion(context.Background(), nodecode.ChatCompletionRequest{
		Messages: []nodecode.Message{{Role: nodecode.RoleUser, Content: "hi"}},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !nodecode.IsInsufficientBalance(err) {
		t.Fatalf("IsInsufficientBalance = false for %v", err)
	}
	var apiErr *nodecode.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.RequestID != "req-abc" || apiErr.Refill == nil || apiErr.Refill.MinUSD != 5 {
		t.Fatalf("unexpected apiErr: %+v", apiErr)
	}
}
