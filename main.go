package main

import (
	"context"
	"log"
	"os"

	"github.com/bhawani021/prompt-structured-output-engine/internal/app"
	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
)

func main() {
	app.Run()

	if len(os.Args) > 1 && os.Args[1] == "--llm" {
		client := llm.NewOllamaClient(
			"http://localhost:11434",
			"llama3.2:3b",
		)

		err := app.RunLLM(context.Background(), client)
		if err != nil {
			log.Fatal(err)
		}
	}
}
