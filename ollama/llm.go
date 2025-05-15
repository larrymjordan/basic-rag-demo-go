package ollama

import (
	"context"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"
)

// LLM that generates a response from the gemma3:12b-it-qat model.
func Gemma3(ctx context.Context, prompt string) (string, error) {
	// this sets the timeout for the request, including the retries.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	chatCompletion, err := apiClient.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		Model: shared.ChatModel("gemma3:12b-it-qat"),
		Tools: []openai.ChatCompletionToolParam{{
			Function: openai.FunctionDefinitionParam{
				Name:        "get_wheather",
				Description: openai.String("Get wheather at the given  location"),
				Parameters: openai.FunctionParameters{
					"type": "object",
					"properties": map[string]any{
						"location": map[string]any{
							"type": "string",
						},
					},
					"required": []string{"location"},
				},
			},
		}},
		// this sets the per-retry timeout.
	}, option.WithRequestTimeout(20*time.Second))

	if err != nil {
		return "", err
	}

	return chatCompletion.Choices[0].Message.Content, nil
}
