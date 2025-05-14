package demorago

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// KnowledgeBase is the interface
// that will be used to retrieve the most relevant
// embeddings from the demo database.
type KnowledgeBase interface {
	Query(_ context.Context, prompt string) ([]string, error)
}

// Embeddings is the component that will be used to
// generate embeddings from an input.
type Embeddings func(_ context.Context, input string) ([]float32, error)

// LLM is the component that will be used
// to generate the response from the prompt
// using a large language model.
type LLM func(_ context.Context, prompt string) (string, error)

// RAG is the struct that will be used to run the RAG.
// it contains the retriever, the embeddings, and the generator.
type RAG struct {
	Reciever KnowledgeBase
	Augment  Embeddings
	Generate LLM
}

// Complete completes the prompt using the RAG.
// It returns the answer to the prompt.
func (rag *RAG) Complete(ctx context.Context, prompt string) (string, error) {
	if rag.Reciever == nil ||
		rag.Augment == nil ||
		rag.Generate == nil {

		return "", errors.New("missing components")
	}

	retrieved, err := rag.Reciever.Query(ctx, prompt)

	if err != nil {
		return "", err
	}

	augmentedPrompt := fmt.Sprintf(
		`The following are relevant passages:
		<retrieved_data>
		%s
		</retrieved_data>

		Here's the original user prompt, answer with help of the retrieved data:
		<user_prompt>
		%s
		</user_prompt>
		`,
		strings.Join(retrieved, "\n"),
		prompt,
	)

	return rag.Generate(ctx, augmentedPrompt)
}
