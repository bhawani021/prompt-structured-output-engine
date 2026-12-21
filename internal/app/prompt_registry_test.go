package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/bhawani021/prompt-structured-output-engine/internal/prompt"
	"github.com/bhawani021/prompt-structured-output-engine/internal/structured"
)

func TestGenerateRegisteredComplaintResultUsesActiveVersion(t *testing.T) {

	registry, err := newComplaintRegistry()

	if err != nil {
		t.Fatal(err)
	}

	err = registry.Activate(complaintPromptName, "2.0")

	if err != nil {
		t.Fatal(err)
	}

	client := &chainTestClient{
		responses: []string{
			`{"category":"FRAUD","department":"Fraud Operations"}`,
			`{"category":"FRAUD","department":"Fraud Operations"}`,
		},
	}

	result, err := GenerateRegisteredComplaintResult(
		context.Background(),
		client,
		registry,
		"Unauthorized card transaction",
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Category != "FRAUD" {
		t.Fatal("expected FRAUD")
	}

	if !strings.Contains(
		client.requests[0].Prompt,
		"Additional classification rule",
	) {
		t.Fatal("expected version 2.0 prompt")
	}

	if !strings.Contains(
		client.requests[0].Prompt,
		"Unauthorized card transaction",
	) {
		t.Fatal("complaint variable was not rendered")
	}

	format, ok := client.requests[0].Format.(json.RawMessage)

	if !ok || string(format) != structured.ComplaintSchema {
		t.Fatal("expected complaint JSON Schema")
	}

	err = registry.Activate(complaintPromptName, "1.0")

	if err != nil {
		t.Fatal(err)
	}

	_, err = GenerateRegisteredComplaintResult(
		context.Background(),
		client,
		registry,
		"Unauthorized card transaction",
	)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(
		client.requests[1].Prompt,
		"Additional classification rule",
	) {
		t.Fatal("expected original prompt after rollback")
	}
}

func TestGenerateRegisteredComplaintResultMissingPrompt(t *testing.T) {

	registry := prompt.NewRegistry()

	client := &chainTestClient{}

	_, err := GenerateRegisteredComplaintResult(
		context.Background(),
		client,
		registry,
		"Unauthorized transaction",
	)

	if err == nil {
		t.Fatal("expected missing prompt error")
	}

	if len(client.requests) != 0 {
		t.Fatal("LLM should not be called")
	}
}

func TestGenerateRegisteredComplaintResultRejectsInvalidOutput(t *testing.T) {

	registry, err := newComplaintRegistry()

	if err != nil {
		t.Fatal(err)
	}

	client := &chainTestClient{
		responses: []string{
			`{"category":"FRAUD","department":"Billing Operations"}`,
		},
	}

	_, err = GenerateRegisteredComplaintResult(
		context.Background(),
		client,
		registry,
		"Unauthorized transaction",
	)

	if err == nil {
		t.Fatal("expected validation error")
	}
}
