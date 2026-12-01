// Package nodecode provides a zero-dependency Go client for the [Nodecode] API,
// including [Cyber v1] (nodecode-cyber-v1), Decide v1 (nodecode-decide-v1),
// and Image v1 (nodecode-image-v1).
//
// Nodecode's hosted inference API is operated by Foresight Labs (an EU entity)
// with zero data retention and exposes OpenAI-compatible chat completions,
// streaming server-sent events, model catalog pricing, account usage meters,
// and image generation from https://api.nodecode.ai/v1.
//
// # Quickstart
//
// Create an API key (sk-nc-...) at [API keys] and export it as
// NODECODE_API_KEY (or pass [WithAPIKey]):
//
//	client := nodecode.NewClient()
//	resp, err := client.ChatCompletion(ctx, nodecode.ChatCompletionRequest{
//		Model: nodecode.ModelCyberV1,
//		Messages: []nodecode.Message{
//			{Role: nodecode.RoleUser, Content: "22/tcp and 8080/tcp are open. What next, in order?"},
//		},
//		MaxTokens: 600,
//	})
//
// # Reasoning models
//
// Cyber v1 thinks before writing its answer, and max_tokens covers both
// reasoning and final output. Give calls at least a few hundred tokens so the
// model finishes reasoning and emits content. Access the thinking trace via
// [Message.ReasoningText] or [ChunkDelta.ReasoningText].
//
// # Links
//
//   - [Nodecode] - homepage and hosted inference overview
//   - [Cyber v1] - abliterated security reasoning model (1M context)
//   - [Cyber v1 API quickstart] - endpoints, reasoning notes, and wire shapes
//   - [Models and providers] - Cyber v1, Decide v1, and Image v1 reference
//   - [Pricing] - weekday, weekend, cached input, and long-context rates
//   - [API keys] - create and manage keys
//
// [Nodecode]: https://nodecode.ai/
// [Cyber v1]: https://nodecode.ai/cyber
// [Cyber v1 API quickstart]: https://nodecode.ai/docs/cyber
// [Models and providers]: https://nodecode.ai/docs/models
// [Pricing]: https://nodecode.ai/docs/pricing
// [API keys]: https://nodecode.ai/account/keys
package nodecode
