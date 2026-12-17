package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
)

type strategyTestClient struct {
	requests []llm.Request
	fail     bool
}

func (client *strategyTestClient) Generate(
	ctx context.Context,
	request llm.Request,
) (llm.Response, error) {

	client.requests = append(client.requests, request)

	if client.fail {
		return llm.Response{}, errors.New("LLM failure")
	}

	return llm.Response{
		Text: "FRAUD",
	}, nil
}

func TestRunPromptStrategies(t *testing.T) {

	client := &strategyTestClient{}

	err := RunPromptStrategies(
		context.Background(),
		client,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(client.requests) != 3 {
		t.Fatal("Expected three LLM requests")
	}

	for _, request := range client.requests {

		if !strings.Contains(
			request.Prompt,
			"Someone used my card without permission.",
		) {
			t.Fatal("Complaint is missing")
		}

		if request.Options != client.requests[0].Options {
			t.Fatal("Generation options should remain identical")
		}
	}
}

func TestRunPromptStrategiesFailure(t *testing.T) {

	client := &strategyTestClient{
		fail: true,
	}

	err := RunPromptStrategies(
		context.Background(),
		client,
	)

	if err == nil {
		t.Fatal("Expected LLM failure")
	}

	if len(client.requests) != 1 {
		t.Fatal("Expected execution to stop after failure")
	}
}
