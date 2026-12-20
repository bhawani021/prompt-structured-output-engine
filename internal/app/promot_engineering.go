package app

import (
	"context"
	"fmt"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
)

func RunPromptEngineering(
	ctx context.Context,
	client llm.Client,
) error {

	complaint := "A charge appeared on my account that I don't recognize"

	caseContext := "This dispute change is an annual card fee " +
		"changed by the bank, not a merchant purchase"

	modes := []prompt.EngineeringMode{
		prompt.RoleBased,
		prompt.InstructionBased,
		prompt.ContextBased,
		prompt.Combined,
	}

	options := llm.GenerationOptions{
		Temperature: 0.2,
		TopP:        0.9,
		TopK:        40,
		NumPredict:  150,
	}

	for _, mode := range modes {
		renderPrompt, err := prompt.BuildEngineeredPrompt(
			mode,
			complaint,
			caseContext,
		)

		if err != nil {
			return err
		}

		request := llm.Request{
			Prompt:  renderPrompt,
			Options: options,
		}

		response, err := client.Generate(ctx, request)
		if err != nil {
			return fmt.Errorf("generate %s prompt: %w", mode, err)
		}

		fmt.Println("Mode: ", mode)
		fmt.Println("Prompt: ", renderPrompt)
		fmt.Println("Response: ", response.Text)
		fmt.Println()
	}

	return nil
}
