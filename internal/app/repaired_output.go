package app

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
	"github.com/bhawani021/prompt-structured-output-engine/internal/structured"
)

const maxRepairRetries = 2

func RunRepairedOutput(
	ctx context.Context,
	client llm.Client,
) error {

	complaint := "Someone used my credit card without permission."

	result, err := GenerateRepairedComplaintResult(
		ctx,
		client,
		complaint,
	)

	if err != nil {
		return err
	}

	fmt.Println("Complaint: ", complaint)
	fmt.Println("Category: ", result.Category)
	fmt.Println("Department: ", result.Department)
	fmt.Println("Validation: PASSED")

	return nil
}

func GenerateRepairedComplaintResult(
	ctx context.Context,
	client llm.Client,
	complaint string,
) (structured.ComplaintResult, error) {

	response, err := generateComplainResponse(
		ctx,
		client,
		complaint,
		json.RawMessage(structured.ComplaintSchema),
	)

	if err != nil {
		return structured.ComplaintResult{}, err
	}

	result, validationErr := structured.ParseValidatedComplaintResult(response)

	for retry := 0; validationErr != nil && retry < maxRepairRetries; retry++ {

		response, err := generateRepairResponse(
			ctx,
			client,
			complaint,
			response,
			validationErr.Error(),
		)

		if err != nil {
			return structured.ComplaintResult{}, err
		}

		result, validationErr = structured.ParseValidatedComplaintResult(response)
	}

	if validationErr != nil {
		return structured.ComplaintResult{},
			fmt.Errorf(
				"validation failed after %d attempts: %w",
				maxRepairRetries+1,
				validationErr,
			)
	}

	return result, nil
}

func generateRepairResponse(
	ctx context.Context,
	client llm.Client,
	complaint string,
	previousOutput string,
	validationError string,
) (string, error) {

	engine := prompt.NewTemplateEngine()

	renderedPrompt, err := engine.Render(
		prompt.RepairTemplate,
		map[string]string{
			"Complaint":       complaint,
			"PreviousOutput":  previousOutput,
			"ValidationError": validationError,
		},
	)

	if err != nil {
		return "", err
	}

	return generateFormattedResponse(
		ctx,
		client,
		renderedPrompt,
		json.RawMessage(structured.ComplaintSchema),
	)

}
