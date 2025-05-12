package ollama

import (
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// apiClient OpenAI compatibility client.
var apiClient = openai.NewClient(
	option.WithAPIKey("ollama"),
	option.WithBaseURL("http://localhost:11434/v1"),
	option.WithMaxRetries(3),
)
