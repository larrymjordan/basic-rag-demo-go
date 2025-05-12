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
	var err error

	rag := demorago.RAG{
		Augment:  ollama.MxbaiEmbedLarge,
		Generate: ollama.Gemma3,
	}

	demoDB, err := qdrant.NewDemoDB(1024, rag.Augment)

	if err != nil {
		return err
	}

	defer demoDB.Close()

	rag.Reciever = demoDB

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
