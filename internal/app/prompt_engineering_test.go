package app

import (
	"context"
	"strings"
	"testing"
)

func TestRunPromptEngineering(t *testing.T) {

	client := &strategyTestClient{}

	err := RunPromptEngineering(
		context.Background(),
		client,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(client.requests) != 4 {
		t.Fatal("Expected four LLM requests")
	}

	for _, request := range client.requests {

		if request.Options != client.requests[0].Options {
			t.Fatal("Generation options should remain identical")
		}

		if !strings.Contains(
			request.Prompt,
			"A charge appeared on my account",
		) {
			t.Fatal("Complaint is missing")
		}
	}
}

func TestRunPromptEngineeringFailure(t *testing.T) {

	client := &strategyTestClient{
		fail: true,
	}

	err := RunPromptEngineering(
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
