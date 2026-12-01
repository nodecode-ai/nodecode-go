# nodecode-go

[![Go Reference](https://pkg.go.dev/badge/github.com/nodecode-ai/nodecode-go.svg)](https://pkg.go.dev/github.com/nodecode-ai/nodecode-go)

Zero-dependency Go client for the [Nodecode](https://nodecode.ai/) API, built for [Cyber v1](https://nodecode.ai/cyber) (`nodecode-cyber-v1`), Decide v1 (`nodecode-decide-v1`), and Image v1 (`nodecode-image-v1`).

Operated by Foresight Labs (EU entity) with zero data retention.

## Install

```sh
go get github.com/nodecode-ai/nodecode-go
```

Requires Go 1.22+. Uses the Go standard library only.

## Quickstart

Create an API key (`sk-nc-...`) at [nodecode.ai/account/keys](https://nodecode.ai/account/keys) and set `NODECODE_API_KEY`:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/nodecode-ai/nodecode-go"
)

func main() {
	client := nodecode.NewClient() // reads NODECODE_API_KEY

	resp, err := client.ChatCompletion(context.Background(), nodecode.ChatCompletionRequest{
		Model: nodecode.ModelCyberV1,
		Messages: []nodecode.Message{
			{Role: nodecode.RoleUser, Content: "22/tcp and 8080/tcp are open. What next, in order?"},
		},
		MaxTokens: 600,
	})
	if err != nil {
		log.Fatal(err)
	}

	msg := resp.Choices[0].Message
	fmt.Println("Reasoning:", msg.ReasoningText())
	fmt.Println("Answer:", msg.Content)
}
```

## Streaming (SSE)

```go
stream, err := client.ChatCompletionStream(ctx, nodecode.ChatCompletionRequest{
	Model: nodecode.ModelCyberV1,
	Messages: []nodecode.Message{
		{Role: nodecode.RoleUser, Content: "Audit this Dockerfile for privilege escalation."},
	},
	MaxTokens: 1024,
})
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

for stream.Next() {
	chunk := stream.Chunk()
	if len(chunk.Choices) > 0 {
		fmt.Print(chunk.Choices[0].Delta.Content)
	}
}
if err := stream.Err(); err != nil {
	log.Fatal(err)
}
```

## Reasoning token budget

Cyber v1 thinks first, and `max_tokens` covers both thinking and final output. Passing a very small `max_tokens` (such as 100) can exhaust the budget during reasoning and return empty `Content` with `finish_reason: "length"`. Give calls at least a few hundred tokens.

## Models, usage, and images

- `client.ListModels(ctx)` / `client.GetModel(ctx, nodecode.ModelCyberV1)` - live model list and pricing (works without an API key, costs nothing).
- `client.Usage(ctx)` - remaining balance, plan allowance, and running concurrency slots (`GET /v1/usage`, costs nothing).
- `client.GenerateImage(ctx, req)` - Image v1 (`nodecode-image-v1`) via `POST /v1/images/generations` with `DecodeBytes()` for `b64_json`.
- `nodecode.IsInsufficientBalance(err)` / `nodecode.IsRateLimited(err)` / `nodecode.IsUnauthorized(err)` - typed `*nodecode.APIError` helpers including `Refill` metadata on HTTP 402.

## Documentation

- [Nodecode](https://nodecode.ai/)
- [Cyber v1](https://nodecode.ai/cyber)
- [Cyber v1 API quickstart](https://nodecode.ai/docs/cyber)
- [Models and providers](https://nodecode.ai/docs/models)
- [Pricing](https://nodecode.ai/docs/pricing)

## License

MIT. Copyright (c) 2026 Foresight Labs.
