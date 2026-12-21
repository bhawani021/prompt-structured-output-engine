package app

import (
	"context"
	"encoding/json"
	"testing"
)

func TestGenerateValidatedComplaintResult(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			`{
				"category": "FRAUD",
				"department": "Fraud Operations"
			}`,
		},
	}

	result, err := GenerateValidatedComplaintResult(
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

	_, exists := client.requests[0].Format.(json.RawMessage)

	if !exists {
		t.Fatal("Expected JSON Schema")
	}

	if result.Category != "FRAUD" {
		t.Fatal("Incorrect category")
	}

	if result.Department != "Fraud Operations" {
		t.Fatal("Incorrect department")
	}
}

func TestGenerateValidatedComplaintResultFailure(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			`{
				"category": "FRAUD",
				"department": "Billing Operations"
			}`,
		},
	}

	_, err := GenerateValidatedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected business validation error")
	}
}
