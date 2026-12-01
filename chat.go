package nodecode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Standard chat message roles.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// Message is a single turn in a chat completion conversation.
//
// Cyber v1 is a reasoning model: assistant replies carry thinking in Reasoning
// (or ReasoningContent on compatible gateways) and the final answer in Content.
// See the [Cyber v1 API quickstart] for reasoning token budgeting guidance.
//
// [Cyber v1 API quickstart]: https://nodecode.ai/docs/cyber
type Message struct {
	Role             string     `json:"role"`
	Content          string     `json:"content,omitempty"`
	Reasoning        string     `json:"reasoning,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
	Name             string     `json:"name,omitempty"`
	ToolCallID       string     `json:"tool_call_id,omitempty"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
}

// ReasoningText returns the message's reasoning trace, checking Reasoning first
// and falling back to ReasoningContent.
func (m Message) ReasoningText() string {
	if m.Reasoning != "" {
		return m.Reasoning
	}
	return m.ReasoningContent
}

// Tool describes a callable function offered to the model.
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction defines a function tool's name, description, and JSON Schema parameters.
type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
	Strict      *bool  `json:"strict,omitempty"`
}

// ToolCall represents a tool invocation requested by the assistant.
type ToolCall struct {
	Index    *int             `json:"index,omitempty"`
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type,omitempty"`
	Function ToolCallFunction `json:"function"`
}

// ToolCallFunction carries the function name and JSON-encoded arguments.
type ToolCallFunction struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

// ResponseFormat controls structured output formatting on chat completions.
type ResponseFormat struct {
	Type       string `json:"type"`
	JSONSchema any    `json:"json_schema,omitempty"`
}

// StreamOptions configures additional metadata returned during SSE streaming.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

// ChatCompletionRequest is the request payload for POST /v1/chat/completions.
//
// If Model is empty, [Client.ChatCompletion] and [Client.ChatCompletionStream]
// default to [ModelCyberV1]. Because Cyber v1 thinks before answering and
// MaxTokens includes reasoning tokens, leave enough headroom (at least a few
// hundred tokens) to avoid empty content with finish_reason "length".
// See https://nodecode.ai/docs/cyber for wire details.
type ChatCompletionRequest struct {
	Model               string          `json:"model"`
	Messages            []Message       `json:"messages"`
	MaxTokens           int             `json:"max_tokens,omitempty"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
	TopP                *float64        `json:"top_p,omitempty"`
	Stop                []string        `json:"stop,omitempty"`
	Tools               []Tool          `json:"tools,omitempty"`
	ToolChoice          any             `json:"tool_choice,omitempty"`
	ParallelToolCalls   *bool           `json:"parallel_tool_calls,omitempty"`
	ResponseFormat      *ResponseFormat `json:"response_format,omitempty"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
	Seed                *int            `json:"seed,omitempty"`
	User                string          `json:"user,omitempty"`
	Stream              bool            `json:"stream,omitempty"`
	StreamOptions       *StreamOptions  `json:"stream_options,omitempty"`
}

// ChatCompletionResponse is the non-streaming response from POST /v1/chat/completions.
type ChatCompletionResponse struct {
	ID                string      `json:"id"`
	Object            string      `json:"object"`
	Created           int64       `json:"created"`
	Model             string      `json:"model"`
	SystemFingerprint string      `json:"system_fingerprint,omitempty"`
	Choices           []Choice    `json:"choices"`
	Usage             *TokenUsage `json:"usage,omitempty"`
}

// Choice is one candidate completion returned by the model.
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// TokenUsage reports prompt, cached, reasoning, and completion token counts.
// See [Nodecode pricing] for cached input and long-context rates.
//
// [Nodecode pricing]: https://nodecode.ai/docs/pricing
type TokenUsage struct {
	PromptTokens            int                      `json:"prompt_tokens"`
	CompletionTokens        int                      `json:"completion_tokens"`
	TotalTokens             int                      `json:"total_tokens"`
	PromptTokensDetails     *PromptTokensDetails     `json:"prompt_tokens_details,omitempty"`
	CompletionTokensDetails *CompletionTokensDetails `json:"completion_tokens_details,omitempty"`
}

// PromptTokensDetails breaks down prompt tokens, including prefix cache hits.
type PromptTokensDetails struct {
	CachedTokens int `json:"cached_tokens"`
}

// CompletionTokensDetails breaks down completion tokens, including reasoning tokens.
type CompletionTokensDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

// ChatCompletion sends a non-streaming POST /v1/chat/completions request.
//
// If req.Model is empty, it defaults to [ModelCyberV1]. Stream is forced false;
// use [Client.ChatCompletionStream] for server-sent events.
func (c *Client) ChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if req.Model == "" {
		req.Model = ModelCyberV1
	}
	req.Stream = false

	var out ChatCompletionResponse
	if err := c.doJSON(ctx, http.MethodPost, "/chat/completions", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ChatCompletionChunk is one server-sent event payload from a streaming completion.
type ChatCompletionChunk struct {
	ID                string        `json:"id"`
	Object            string        `json:"object"`
	Created           int64         `json:"created"`
	Model             string        `json:"model"`
	SystemFingerprint string        `json:"system_fingerprint,omitempty"`
	Choices           []ChunkChoice `json:"choices"`
	Usage             *TokenUsage   `json:"usage,omitempty"`
}

// ChunkChoice is one incremental choice delta inside a [ChatCompletionChunk].
type ChunkChoice struct {
	Index        int        `json:"index"`
	Delta        ChunkDelta `json:"delta"`
	FinishReason string     `json:"finish_reason,omitempty"`
}

// ChunkDelta holds incremental content, reasoning, or tool-call fragments.
type ChunkDelta struct {
	Role             string     `json:"role,omitempty"`
	Content          string     `json:"content,omitempty"`
	Reasoning        string     `json:"reasoning,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
}

// ReasoningText returns the incremental reasoning fragment, checking Reasoning
// first and falling back to ReasoningContent.
func (d ChunkDelta) ReasoningText() string {
	if d.Reasoning != "" {
		return d.Reasoning
	}
	return d.ReasoningContent
}

// ChatStream reads server-sent events from a streaming chat completion.
// Callers must always call Close when finished to release the HTTP connection.
type ChatStream struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
	current ChatCompletionChunk
	err     error
	done    bool
}

const maxSSELineBytes = 4 * 1024 * 1024

// ChatCompletionStream opens a streaming POST /v1/chat/completions request and
// returns a [ChatStream] over the incoming server-sent event chunks.
//
// If req.Model is empty, it defaults to [ModelCyberV1]. If req.StreamOptions is
// nil, IncludeUsage is enabled so the final chunk carries token usage.
func (c *Client) ChatCompletionStream(ctx context.Context, req ChatCompletionRequest) (*ChatStream, error) {
	if req.Model == "" {
		req.Model = ModelCyberV1
	}
	req.Stream = true
	if req.StreamOptions == nil {
		req.StreamOptions = &StreamOptions{IncludeUsage: true}
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("nodecode: marshal request: %w", err)
	}

	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, decodeAPIError(resp)
	}

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), maxSSELineBytes)

	return &ChatStream{
		body:    resp.Body,
		scanner: sc,
	}, nil
}

// Next advances the stream to the next [ChatCompletionChunk]. It returns false
// when the stream finishes cleanly ([DONE] or EOF) or encounters an error.
// Inspect [ChatStream.Err] after Next returns false.
func (s *ChatStream) Next() bool {
	if s.done || s.err != nil {
		return false
	}

	var dataLines []string
	for s.scanner.Scan() {
		line := strings.TrimRight(s.scanner.Text(), "\r")
		if line == "" {
			if len(dataLines) == 0 {
				continue
			}
			if ok := s.parseEvent(strings.Join(dataLines, "\n")); ok {
				return true
			}
			dataLines = dataLines[:0]
			if s.done || s.err != nil {
				return false
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "data:") {
			val := strings.TrimPrefix(line, "data:")
			val = strings.TrimPrefix(val, " ")
			dataLines = append(dataLines, val)
		}
	}

	if err := s.scanner.Err(); err != nil && !errors.Is(err, io.EOF) {
		s.err = fmt.Errorf("nodecode: read stream: %w", err)
		s.done = true
		return false
	}

	if len(dataLines) > 0 {
		if ok := s.parseEvent(strings.Join(dataLines, "\n")); ok {
			return true
		}
	}

	s.done = true
	return false
}

func (s *ChatStream) parseEvent(data string) bool {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return false
	}
	if trimmed == "[DONE]" {
		s.done = true
		return false
	}

	var chunk ChatCompletionChunk
	if err := json.Unmarshal([]byte(trimmed), &chunk); err != nil {
		s.err = fmt.Errorf("nodecode: decode stream chunk: %w", err)
		s.done = true
		return false
	}
	s.current = chunk
	return true
}

// Chunk returns the most recent [ChatCompletionChunk] read by [ChatStream.Next].
func (s *ChatStream) Chunk() ChatCompletionChunk {
	return s.current
}

// Err returns the first non-EOF error encountered while reading the stream.
func (s *ChatStream) Err() error {
	return s.err
}

// Close closes the underlying HTTP response body.
func (s *ChatStream) Close() error {
	s.done = true
	if s.body == nil {
		return nil
	}
	return s.body.Close()
}
