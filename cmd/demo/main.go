package main

import (
	"context"
	"log"

	"github.com/joho/godotenv"
	"github.com/larrymjordan/demorago/demo"
)

func main() {
	godotenv.Load()

	err := demo.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}
}
