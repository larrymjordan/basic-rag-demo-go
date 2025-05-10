package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/larrymjordan/demorago"
	"github.com/larrymjordan/demorago/ollama"
	"github.com/larrymjordan/demorago/qdrant"
)

func main() {
	godotenv.Load()

	err := run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	embedder := ollama.MxbaiEmbedLarge

	demoDB, err := qdrant.NewDemoDB(1024, embedder)

	if err != nil {
		return err
	}

	rag := demorago.RAG{
		Reciever: demoDB,
		Augment:  embedder,
		Generate: ollama.Gemma3,
	}

	fmt.Print("Enter a prompt: ")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		prompt := scanner.Text()
		answer, err := rag.Complete(ctx, prompt)

		if err != nil {
			return err
		}

		fmt.Printf(">>: %s\n", answer)
		fmt.Print("Enter a prompt: ")
	}

	return nil
}
