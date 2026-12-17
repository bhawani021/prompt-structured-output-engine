package app

import (
	"context"
	"fmt"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
)

func RunPromptStrategies(
	ctx context.Context,
	client llm.Client,
) error {

	complaint := "Someone used my card without permission."

	strategies := []prompt.Strategy{
		prompt.ZeroShot,
		prompt.OneShot,
		prompt.FewShot,
	}

	options := llm.GenerationOptions{
		Temperature: 0.2,
		TopK:        40,
		TopP:        0.9,
		NumPredict:  150,
	}

	for _, strategy := range strategies {

		renderPrompt, err := prompt.BuildPrompt(strategy, complaint)

		if err != nil {
			return err
		}

		request := llm.Request{
			Prompt:  renderPrompt,
			Options: options,
		}

		response, err := client.Generate(ctx, request)
		if err != nil {
			return err
		}

		fmt.Println("Strategy: ", strategy)
		fmt.Println("Prompt: ", renderPrompt)
		fmt.Println("Response: ", response.Text)
		fmt.Println()
	}

	return nil
}
