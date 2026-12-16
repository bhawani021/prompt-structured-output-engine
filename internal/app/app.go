package app

import (
	"context"
	"fmt"
	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"runtime"
)

func Name() string {
	return "Prompt and Structed output Engineering platform"
}

func Version() string {
	return "1.1.0"
}

func Run() {
	fmt.Println(Name())
	fmt.Println("Version: ", Version())
	fmt.Println("Go Version: ", runtime.Version())
	fmt.Println("Operating System: ", runtime.GOOS)
	fmt.Println("Status: Initialized")
}

func RunLLM(ctx context.Context, client llm.Client) error {
	request := llm.Request{
		Prompt: "What is a duplicate credit card transaction",
		Options: llm.GenerationOptions{
			Temperature: 0.2,
			TopK:        40,
			TopP:        0.9,
			NumPredict:  150,
		},
	}

	response, err := client.Generate(ctx, request)
	if err != nil {
		return err
	}

	fmt.Println("Prompt: ", request.Prompt)
	fmt.Println("Response: ", response.Text)

	return nil
}
