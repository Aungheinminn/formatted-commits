package openrouter

import (
	"context"
	"fmt"
	openrouter "github.com/revrost/go-openrouter"
)

func ChatCompletion(token string, messages []openrouter.ChatCompletionMessage) (openrouter.ChatCompletionResponse, error) {
	client := openrouter.NewClient(token)
	res, err := client.CreateChatCompletion(
		context.Background(),
		openrouter.ChatCompletionRequest{
			Model:    "openrouter/free",
			Messages: messages,
		},
	)
	if err != nil {
		return openrouter.ChatCompletionResponse{}, fmt.Errorf("failed to create chat completion: %w", err)
	}
	return res, nil
}
