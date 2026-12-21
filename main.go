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

	if len(os.Args) < 2 {
		return
	}

	client := llm.NewOllamaClient(
		"http://localhost:11434",
		"llama3.2:3b",
	)

	ctx := context.Background()

	var err error

	switch os.Args[1] {

	case "--llm":

		err = app.RunLLM(ctx, client)

	case "--template":
		err = app.RunPromptTemplate(ctx, client)

	case "--stategies":
		err = app.RunPromptStrategies(
			ctx, client,
		)

	case "--engineering":
		err := app.RunPromptEngineering(ctx, client)
		if err != nil {
			log.Fatal(err)
		}

	case "--chain":
		err := app.RunPromptChain(ctx, client)
		if err != nil {
			log.Fatal(err)
		}

	case "--structured":
		err := app.RunStructuredOutput(ctx, client)
		if err != nil {
			log.Fatal(err)
		}

	case "--validated":

		err := app.RunValidateOutput(ctx, client)
		if err != nil {
			log.Fatal(err)
		}

	case "--repair":

		err := app.RunRepairedOutput(ctx, client)
		if err != nil {
			log.Fatal(err)
		}

	case "--registry":
		err := app.RunPromptRegistry(ctx, client)

		if err != nil {
			log.Fatal(err)
		}

	default:
		log.Fatal("Unknow execution mode")

	}

	if err != nil {
		log.Fatal(err)
	}

}
