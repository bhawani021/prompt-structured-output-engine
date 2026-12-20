package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
)

type ChainResult struct {
	Summary     string
	Category    string
	RoutingTeam string
}

func RunPromptChain(
	ctx context.Context,
	client llm.Client,
) error {

	complaint := "I noticed that someone used my credit card " +
		"yesterday without my permission. " +
		"Please investigate this transaction."

	result, err := ExecutePromptChain(
		ctx,
		client,
		complaint,
	)

	if err != nil {
		return err
	}

	fmt.Println("Original Complaint: " + complaint)
	fmt.Println("Summary: ", result.Summary)
	fmt.Println("Category: ", result.Category)
	fmt.Println("Routing Team: ", result.RoutingTeam)

	return nil
}

func ExecutePromptChain(
	ctx context.Context,
	client llm.Client,
	complaint string,
) (ChainResult, error) {

	// Step 1: Summarise complaint
	summary, err := generateChainStep(
		ctx,
		client,
		prompt.SummaryTemplate,
		map[string]string{
			"Complaint": complaint,
		},
	)

	if err != nil {
		return ChainResult{}, err
	}

	// Step 2: Classify complaint
	category, err := generateChainStep(
		ctx,
		client,
		prompt.ClassificationTemplate,
		map[string]string{
			"Summary": summary,
		},
	)

	if err != nil {
		return ChainResult{}, err
	}

	// Step 3: Recommend routing team
	routingTeam, err := generateChainStep(
		ctx,
		client,
		prompt.RoutingTemplate,
		map[string]string{
			"Summary":  summary,
			"Category": category,
		})

	if err != nil {
		return ChainResult{}, err
	}

	return ChainResult{
		Summary:     summary,
		Category:    category,
		RoutingTeam: routingTeam,
	}, nil
}

func generateChainStep(
	ctx context.Context,
	client llm.Client,
	templateText string,
	variable map[string]string,
) (string, error) {

	engine := prompt.NewTemplateEngine()

	renderedPrompt, err := engine.Render(
		templateText, variable,
	)

	if err != nil {
		return "", err
	}

	request := llm.Request{
		Prompt: renderedPrompt,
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

	return strings.TrimSpace(response.Text), nil

}
