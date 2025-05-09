package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type prompt struct {
	r  io.Reader
	db *DemoDB
}

func (p prompt) complete() {
	fmt.Print("Enter a prompt: ")
	scanner := bufio.NewScanner(p.r)

	for scanner.Scan() {
		prompt := scanner.Text()

		adjustedPrompt := fmt.Sprintf(
			"Represent this sentence for searching relevant passages: %s",
			prompt,
		)

		matches, err := p.db.Query(adjustedPrompt)

		if err != nil {
			log.Fatalf("Failed to query matches: %v", err)
			return
		}

		prompt = fmt.Sprintf(
			`The following are relevant passages:
		<retrieved_data>
		%s
		</retrieved_data>

		Here's the original user prompt, answer with help of the retrieved data:
		<user_prompt>
		%s
		</user_prompt>
		`,
			strings.Join(matches, "\n"),
			prompt,
		)

		response := generate(prompt)

		fmt.Printf(">>> %s\n", response)
	}
}

func main() {
	godotenv.Load()

	db, err := NewDemoDB(1024, embed)

	if err != nil {
		log.Fatalf("Failed to create DemoDB: %v", err)
		return
	}

	defer db.Close()

	p := prompt{
		r:  os.Stdin,
		db: db,
	}

	p.complete()
}

// embed returns the embedding of the text using
// the mxbai-embed-large model
func embed(text string) []float32 {
	var req struct {
		Model string `json:"model"`
		Input string `json:"input"`
	}

	req.Model = "mxbai-embed-large"
	req.Input = text

	b, err := json.Marshal(&req)

	if err != nil {
		log.Fatalf("Failed to marshal request: %v", err)
		return nil
	}

	resp, err := http.Post("http://localhost:11434/api/embed", "application/json", bytes.NewReader(b))

	if err != nil {
		log.Fatalf("Failed to send request: %v", err)
		return nil
	}

	defer resp.Body.Close()

	var result struct {
		Embeddings [][]float32 `json:"embeddings"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatalf("Failed to decode response: %v", err)
		return nil
	}

	if len(result.Embeddings) == 0 {
		return []float32{}
	}

	return result.Embeddings[0]
}

// generate returns the response from the gemma3:12b-it-qat model
func generate(prompt string) string {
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
		log.Fatalf("Failed to marshal request: %v", err)
		return ""
	}

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewReader(b))

	if err != nil {
		log.Fatalf("Failed to send request: %v", err)
		return ""
	}

	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatalf("Failed to decode response: %v", err)
		return ""
	}

	return result.Response
}
