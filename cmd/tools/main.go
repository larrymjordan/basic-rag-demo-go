package main

import (
	"fmt"
	"log"

	"github.com/larrymjordan/demorago/tools"
)

func main() {
	nyWheather, err := tools.GetNewYorkWheather()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(">> %s\n", nyWheather)
}
