package tools

import (
	"context"
	"encoding/json"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"
)

// apiClient OpenAI compatibility client.
var apiClient = openai.NewClient(
	option.WithAPIKey("ollama"),
	option.WithBaseURL("http://localhost:11434/v1"),
	option.WithMaxRetries(3),
)

func GetNewYorkWheather() (string, error) {
	// this sets the timeout for the request, including the retries.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	params := openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("What is the weather in New York City?"),
		},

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

		Model: shared.ChatModel("qwen3:1.7b"),
		Seed:  openai.Int(0),
	}

	completion, err := apiClient.Chat.Completions.New(
		ctx,
		params,
		option.WithRequestTimeout(20*time.Second),
	)

	if err != nil {
		return "", err
	}

	toolCalls := completion.Choices[0].Message.ToolCalls

	if len(toolCalls) == 0 {
		return "no tool calls found", nil
	}

	// if there was a function call, continue the conversation
	params.Messages = append(params.Messages, completion.Choices[0].Message.ToParam())
	for _, toolCall := range toolCalls {
		if toolCall.Function.Name == "get_wheather" {
			var args map[string]any

			err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args)
			if err != nil {
				return "", err
			}

			location, _ := args["location"].(string)

			wheather := getWeather(location)
			params.Messages = append(params.Messages, openai.ToolMessage(wheather, toolCall.ID))
		}
	}

	completion, err = apiClient.Chat.Completions.New(ctx, params)
	if err != nil {
		return "", err
	}

	return completion.Choices[0].Message.Content, nil
}

// Mock function to simulate weather data retrieval
func getWeather(_ string) string {
	// In a real implementation, this function would call a weather API
	return "Sunny, 25°C"
}
