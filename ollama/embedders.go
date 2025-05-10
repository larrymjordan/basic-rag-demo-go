package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// embeds a string using the mxbai-embed-large model
// returns the embeddings as a slice of float32.
func MxbaiEmbedLarge(_ context.Context, input string) ([]float32, error) {
	var req struct {
		Model string `json:"model"`
		Input string `json:"input"`
	}

	req.Model = "mxbai-embed-large"
	req.Input = input

	b, err := json.Marshal(&req)

	if err != nil {
		return nil, err
	}

	resp, err := http.Post("http://localhost:11434/api/embed", "application/json", bytes.NewReader(b))

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	var result struct {
		Embeddings [][]float32 `json:"embeddings"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Embeddings) == 0 {
		return nil, errors.New("no embeddings found")
	}

	return result.Embeddings[0], nil
}
