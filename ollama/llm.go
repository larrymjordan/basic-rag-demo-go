package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

// generates a response from the gemma3:12b-it-qat model
func Gemma3(ctx context.Context, prompt string) (string, error) {
	var req struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
		Stream bool   `json:"stream"`
	}

	req.Model = "gemma3:12b-it-qat"
	req.Prompt = prompt
	req.Stream = false

	b, err := json.Marshal(&req)

	if err != nil {
		return "", err
	}

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewReader(b))

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	var answer struct {
		Response string `json:"response"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return "", err
	}

	return answer.Response, nil
}
