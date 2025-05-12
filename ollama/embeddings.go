package ollama

import (
	"context"
	"time"

	"github.com/openai/openai-go"
)

// embeds a string using the mxbai-embed-large model
// returns the embeddings as a slice of float32.
func MxbaiEmbedLarge(ctx context.Context, input string) ([]float32, error) {
	// this sets the timeout for the request, including the retries.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	response, err := apiClient.Embeddings.New(ctx, openai.EmbeddingNewParams{
		Model: "mxbai-embed-large",
		Input: openai.EmbeddingNewParamsInputUnion{
			OfString: openai.String(input),
		},
	})

	if err != nil {
		return nil, err
	}

	// convert the embeddings to float32
	return tofloat32(response.Data[0].Embedding), nil
}

// converts a slice of float64 to a slice of float32.
// this is necessary because the openai API returns float64 embeddings.
// and the qdrant client expects float32 embeddings.
func tofloat32(embeddings64 []float64) []float32 {
	embeddings := make([]float32, len(embeddings64))

	for i, embedding := range embeddings64 {
		embeddings[i] = float32(embedding)
	}

	return embeddings
}
