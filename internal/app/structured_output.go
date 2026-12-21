package app

import (
	"context"
	"fmt"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
	"github.com/bhawani021/prompt-structured-output-engine/internal/structured"
)

func RunStructuredOutput(
	ctx context.Context,
	client llm.Client,
) error {

	complaint := "Someone used my credit card without permission"

	result, err := GenerateComplaintResult(
		ctx,
		client,
		complaint,
	)
	if err != nil {
		return err
	}

	fmt.Println("Complaint: ", complaint)
	fmt.Println("Category: ", result.Category)
	fmt.Println("Department", result.Department)

	return nil
}

func GenerateComplaintResult(
	ctx context.Context,
	client llm.Client,
	complaint string,
) (structured.ComplaintResult, error) {

	response, err := generateComplainResponse(
		ctx,
		client,
		complaint,
		"json",
	)

	if err != nil {
		return structured.ComplaintResult{}, err
	}

	return structured.ParseValidatedComplaintResult(response)

}

func generateComplainResponse(
	ctx context.Context,
	client llm.Client,
	complaint string,
	format any,
) (string, error) {

	engine := prompt.NewTemplateEngine()

	renderedPrompt, err := engine.Render(
		prompt.StructuredComplaintTemplate,
		map[string]string{
			"Complaint": complaint,
		},
	)

	if err != nil {
		return "", err
	}

	return generateFormattedResponse(
		ctx,
		client,
		renderedPrompt,
		format,
	)
}

func generateFormattedResponse(
	ctx context.Context,
	client llm.Client,
	renderedPrompt string,
	format any,
) (string, error) {

	request := llm.Request{
		Prompt: renderedPrompt,
		Format: format,
		Options: llm.GenerationOptions{
			Temperature: 0.2,
			TopK:        40,
			TopP:        0.9,
			NumPredict:  150,
		},
	}

	response, err := client.Generate(ctx, request)

	if err != nil {
		return "", err
	}

	return response.Text, nil
}
