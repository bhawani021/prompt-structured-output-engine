package app

import (
	"context"
	"strings"
	"testing"
)

func TestGenerateComplaintResult(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			`{
				"category": "FRAUD",
				"department": "Fraud Operations"
			}`,
		},
	}

	result, err := GenerateComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(client.requests) != 1 {
		t.Fatal("Expected one LLM request")
	}

	if client.requests[0].Format != "json" {
		t.Fatal("Expected JSON format")
	}

	if !strings.Contains(
		client.requests[0].Prompt,
		"Someone used my card.",
	) {
		t.Fatal("Complaint is missing")
	}

	if result.Category != "FRAUD" {
		t.Fatal("Incorrect category")
	}

	if result.Department != "Fraud Operations" {
		t.Fatal("Incorrect department")
	}
}

func TestGenerateComplaintResultInvalidJSON(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			"Invalid JSON response",
		},
	}

	_, err := GenerateComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected JSON parsing error")
	}
}

func TestGenerateComplaintResultFailure(t *testing.T) {

	client := &chainTestClient{
		failAt: 1,
	}

	_, err := GenerateComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected LLM failure")
	}
}
