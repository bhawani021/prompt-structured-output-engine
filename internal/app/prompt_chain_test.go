package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
)

type chainTestClient struct {
	requests  []llm.Request
	responses []string
	failAt    int
}

func (client *chainTestClient) Generate(
	ctx context.Context,
	request llm.Request,
) (llm.Response, error) {

	client.requests = append(client.requests, request)

	callNumber := len(client.requests)

	if callNumber == client.failAt {
		return llm.Response{}, errors.New("LLM failure")
	}

	if callNumber > len(client.responses) {
		return llm.Response{}, errors.New("Unexpected LLM call")
	}

	response := client.responses[callNumber-1]

	return llm.Response{
		Text: response,
	}, nil
}

func TestExecutePromptChain(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			"Unauthorized transaction",
			"FRAUD",
			"Fraud Operations",
		},
	}

	result, err := ExecutePromptChain(
		context.Background(),
		client,
		"Someone used my card without permission.",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(client.requests) != 3 {
		t.Fatal("Expected three LLM calls")
	}

	if result.Summary != "Unauthorized transaction" {
		t.Fatal("Incorrect summary")
	}

	if result.Category != "FRAUD" {
		t.Fatal("Incorrect category")
	}

	if result.RoutingTeam != "Fraud Operations" {
		t.Fatal("Incorrect routing team")
	}

	if !strings.Contains(
		client.requests[0].Prompt,
		"Someone used my card without permission.",
	) {
		t.Fatal("Original complaint was not passed")
	}

	if !strings.Contains(
		client.requests[1].Prompt,
		result.Summary,
	) {
		t.Fatal("Summary was not passed to classification")
	}

	if !strings.Contains(
		client.requests[2].Prompt,
		"Category: FRAUD",
	) {
		t.Fatal("Category was not passed to routing")
	}

	if !strings.Contains(
		client.requests[2].Prompt,
		result.Summary,
	) {
		t.Fatal("Summary was not passed to routing")
	}
}

func TestExecutePromptChainFailure(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			"Unauthorized transaction",
		},
		failAt: 2,
	}

	_, err := ExecutePromptChain(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected LLM failure")
	}

	if len(client.requests) != 2 {
		t.Fatal("Chain should stop after second call")
	}
}
