package app

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
	"github.com/bhawani021/prompt-structured-output-engine/internal/structured"
)

const complaintPromptName = "complaint-classification"

const complaintTemplateV2 = `
Additional classification rule:

If a complaint describes an unauthorized transaction,
classify it as FRAUD even if it also mentions charges.

` + prompt.StructuredComplaintTemplate

func newComplaintRegistry() (*prompt.Registry, error) {

	registry := prompt.NewRegistry()

	promptDefinition1 := prompt.PromptDefinition{
		Name:     complaintPromptName,
		Version:  "1.0",
		Template: prompt.StructuredComplaintTemplate,
	}

	err := registry.Register(promptDefinition1)
	if err != nil {
		return nil, err
	}

	promptDefinition2 := prompt.PromptDefinition{
		Name:     complaintPromptName,
		Version:  "2.0",
		Template: complaintTemplateV2,
	}

	err = registry.Register(promptDefinition2)

	if err != nil {
		return nil, err
	}

	return registry, nil

}

func GenerateRegisteredComplaintResult(
	ctx context.Context,
	client llm.Client,
	registry *prompt.Registry,
	complaint string,
) (structured.ComplaintResult, error) {

	definition, err := registry.Active(complaintPromptName)

	if err != nil {
		return structured.ComplaintResult{}, err
	}

	engine := prompt.NewTemplateEngine()

	renderedPrompt, err := engine.Render(
		definition.Template,
		map[string]string{
			"Complaint": complaint,
		},
	)

	if err != nil {
		return structured.ComplaintResult{}, err
	}

	response, err := generateFormattedResponse(
		ctx,
		client,
		renderedPrompt,
		json.RawMessage(structured.ComplaintSchema),
	)
	if err != nil {
		return structured.ComplaintResult{}, err
	}

	return structured.ParseValidatedComplaintResult(response)
}

func RunPromptRegistry(
	ctx context.Context,
	client llm.Client,
) error {

	registry, err := newComplaintRegistry()

	if err != nil {
		return err
	}

	fmt.Println("Registered prompt version: 1.0. 2.0")
	fmt.Println("Initial active version: 1.0")

	err = registry.Activate(complaintPromptName, "2.0")
	if err != nil {
		return err
	}

	fmt.Println("Activated version: 2.0")

	result, err := GenerateRegisteredComplaintResult(
		ctx,
		client,
		registry,
		"Someone used my card without permission and charged me.",
	)

	if err != nil {
		return err
	}

	fmt.Println("Category: ", result.Category)
	fmt.Println("Department: ", result.Department)

	err = registry.Activate(complaintPromptName, "1.0")
	if err != nil {
		return err
	}

	fmt.Println("Rollback successful, Active version: 1.0")

	return nil
}
