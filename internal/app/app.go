package app

import (
	"context"
	"fmt"
	"runtime"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
)

func Name() string {
	return "Prompt and Structured output Engineering platform"
}

func Version() string {
	return "1.8.0"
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

func RunPromptTemplate(
	ctx context.Context,
	client llm.Client,
) error {

	engine := prompt.NewTemplateEngine()

	variables := map[string]string{
		"CustomerName": "John",
		"Complaint":    "My credit card was charged twice for INR 5,000.",
	}

	generatePrompt, err := engine.Render(
		prompt.ComplaintTemplate,
		variables,
	)
	if err != nil {
		return err
	}

	request := llm.Request{
		Prompt: generatePrompt,
		Options: llm.GenerationOptions{
			Temperature: 0.2,
			TopK:        40,
			TopP:        0.9,
			NumPredict:  150,
		},
	}

	fmt.Println("Generated Prompt: ")
	fmt.Println(generatePrompt)

	response, err := client.Generate(ctx, request)
	if err != nil {
		return err
	}

	fmt.Println("\nLLM Response:")
	fmt.Println(response.Text)

	return nil
}
