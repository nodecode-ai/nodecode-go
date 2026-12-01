package nodecode_test

import (
	"context"
	"fmt"
	"log"

	"github.com/nodecode-ai/nodecode-go"
)

func ExampleClient_ChatCompletion() {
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
	fmt.Println(msg.Content)
}

func ExampleClient_ChatCompletionStream() {
	client := nodecode.NewClient()

	stream, err := client.ChatCompletionStream(context.Background(), nodecode.ChatCompletionRequest{
		Model: nodecode.ModelCyberV1,
		Messages: []nodecode.Message{
			{Role: nodecode.RoleUser, Content: "Review this nginx config for header smuggling."},
		},
		MaxTokens: 800,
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
}

func ExampleClient_ListModels() {
	// ListModels works without an API key and costs nothing.
	client := nodecode.NewClient()
	models, err := client.ListModels(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range models.Data {
		fmt.Println(m.ID, m.Name)
	}
}
