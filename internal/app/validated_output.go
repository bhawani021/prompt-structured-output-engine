package app

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/structured"
)

func RunValidateOutput(
	ctx context.Context,
	client llm.Client,
) error {

	complaint := "Someone used my credit card without permission"

	result, err := GenerateValidatedComplaintResult(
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

func GenerateValidatedComplaintResult(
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

	return structured.ParseValidatedComplaintResult(response)
}
